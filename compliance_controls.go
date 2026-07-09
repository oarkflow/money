package money

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"sort"
	"strconv"
	"time"
)

// MoneyRecord is the recommended database/API persistence shape.
// Store currency, minor amount, and scale in separate columns/fields instead of localized strings.
type MoneyRecord struct {
	Currency string `json:"currency"`
	Minor    int64  `json:"minor"`
	Scale    int8   `json:"scale"`
}

func NewMoneyRecord(m Money) MoneyRecord {
	return MoneyRecord{Currency: m.currency.Code, Minor: m.amount, Scale: m.currency.Decimals}
}

func (r MoneyRecord) Money() (Money, error) {
	code, err := normalizeCurrencyCodeStrict(r.Currency)
	if err != nil || code != r.Currency {
		return Money{}, ErrInvalidCurrency
	}
	if err := validateDecimals(r.Scale); err != nil {
		return Money{}, err
	}
	if c, ok := GetCurrency(r.Currency); ok {
		if c.Decimals != r.Scale {
			return Money{}, ErrInvalidCurrency
		}
		return Money{amount: r.Minor, currency: c}, nil
	}
	c, err := newCurrencyChecked(r.Currency, r.Scale, "", "")
	if err != nil {
		return Money{}, err
	}
	return Money{amount: r.Minor, currency: c}, nil
}

// CurrencySnapshot fingerprints the in-process currency reference data used by calculations.
type CurrencySnapshot struct {
	CapturedAt time.Time
	Frozen     bool
	Currencies []Currency
	Hash       AuditHash
}

func NewCurrencySnapshot() CurrencySnapshot {
	registryMu.RLock()
	items := make([]Currency, 0, len(registry))
	for _, c := range registry {
		items = append(items, c)
	}
	frozen := registryFrozen
	registryMu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	s := CurrencySnapshot{CapturedAt: time.Now().UTC(), Frozen: frozen, Currencies: items}
	s.Hash = hashCurrencySnapshot(items, frozen)
	return s
}

func VerifyCurrencySnapshot(s CurrencySnapshot) bool {
	items := append([]Currency(nil), s.Currencies...)
	sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	return s.Hash == hashCurrencySnapshot(items, s.Frozen)
}

func hashCurrencySnapshot(items []Currency, frozen bool) AuditHash {
	h := sha256.New()
	if frozen {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	for _, c := range items {
		h.Write([]byte(c.Code))
		h.Write([]byte{0, byte(c.Decimals), 0})
		h.Write([]byte(c.Symbol))
		h.Write([]byte{0})
		h.Write([]byte(c.Name))
		h.Write([]byte{0})
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}

func (h AuditHash) Hex() string { return hex.EncodeToString(h[:]) }

func ParseAuditHashHex(s string) (AuditHash, error) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != sha256.Size {
		return AuditHash{}, ErrInvalidFormat
	}
	var h AuditHash
	copy(h[:], b)
	return h, nil
}

func HashAuditFields(fields map[string]string) AuditHash {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write([]byte(fields[k]))
		h.Write([]byte{0})
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}

// SignAuditHash attaches an application-owned HMAC to an audit hash.
// Use a key from KMS/HSM or a secret manager; do not hard-code it.
func SignAuditHash(hash AuditHash, key []byte) ([]byte, error) {
	if len(key) < 32 {
		return nil, ErrInvalidFormat
	}
	m := hmac.New(sha256.New, key)
	m.Write(hash[:])
	return m.Sum(nil), nil
}

func VerifyAuditHashSignature(hash AuditHash, sig, key []byte) bool {
	want, err := SignAuditHash(hash, key)
	if err != nil {
		return false
	}
	return hmac.Equal(sig, want)
}

// FXQuote captures the auditable source context around a rate used for conversion.
type FXQuote struct {
	Rate       FXRate
	Provider   string
	QuoteID    string
	ReceivedAt time.Time
	ExpiresAt  time.Time
	MetaHash   AuditHash
}

func (q FXQuote) Validate(at time.Time, maxAge time.Duration) error {
	if _, err := NewFXRate(q.Rate.From, q.Rate.To, q.Rate.Rate, q.Rate.Precision, q.Rate.Timestamp); err != nil {
		return err
	}
	if q.Provider == "" || q.QuoteID == "" {
		return ErrInvalidFormat
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	if !q.ExpiresAt.IsZero() && at.After(q.ExpiresAt) {
		return ErrInvalidFXPath
	}
	if maxAge > 0 && at.Sub(q.Rate.Timestamp) > maxAge {
		return ErrInvalidFXPath
	}
	return nil
}

func ConvertFXWithQuote(m Money, quote FXQuote, at time.Time, maxAge time.Duration, rounding RoundingMode) (Money, AuditHash, error) {
	if err := quote.Validate(at, maxAge); err != nil {
		return Money{}, AuditHash{}, err
	}
	out, err := ConvertFX(m, quote.Rate, rounding)
	if err != nil {
		return Money{}, AuditHash{}, err
	}
	meta := HashAuditFields(map[string]string{
		"provider":     quote.Provider,
		"quote_id":     quote.QuoteID,
		"from":         quote.Rate.From.Code,
		"to":           quote.Rate.To.Code,
		"rate":         strconv.FormatInt(quote.Rate.Rate, 10),
		"precision":    strconv.FormatInt(int64(quote.Rate.Precision), 10),
		"source_minor": strconv.FormatInt(m.amount, 10),
		"target_minor": strconv.FormatInt(out.amount, 10),
		"timestamp":    strconv.FormatInt(quote.Rate.Timestamp.UnixNano(), 10),
		"meta_hash":    quote.MetaHash.Hex(),
	})
	return out, meta, nil
}

type ReconciliationResult struct {
	Currency      Currency
	DebitTotal    Money
	CreditTotal   Money
	Balanced      bool
	Difference    Money
	EntryCount    int
	ChainVerified bool
	SnapshotHash  AuditHash
	CalculatedAt  time.Time
}

func ReconcileJournal(entries []JournalEntry) ([]ReconciliationResult, error) {
	chainOK := VerifyJournalChain(entries)
	trial, err := JournalTrialBalance(entries)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(trial))
	for k := range trial {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]ReconciliationResult, 0, len(keys))
	for _, k := range keys {
		t := trial[k]
		diff, err := t.Debit.Sub(t.Credit)
		if err != nil {
			return nil, err
		}
		balanced := diff.amount == 0
		res := ReconciliationResult{
			Currency:      t.Debit.currency,
			DebitTotal:    t.Debit,
			CreditTotal:   t.Credit,
			Balanced:      balanced,
			Difference:    diff,
			EntryCount:    len(entries),
			ChainVerified: chainOK,
			CalculatedAt:  time.Now().UTC(),
		}
		res.SnapshotHash = hashReconciliationResult(res)
		out = append(out, res)
	}
	return out, nil
}

func hashReconciliationResult(r ReconciliationResult) AuditHash {
	h := sha256.New()
	h.Write([]byte(r.Currency.Code))
	h.Write([]byte{byte(r.Currency.Decimals)})
	var buf [16]byte
	binary.BigEndian.PutUint64(buf[:8], uint64(r.DebitTotal.amount))
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(r.CreditTotal.amount))
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(r.Difference.amount))
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(r.EntryCount))
	h.Write(buf[:8])
	if r.ChainVerified {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}

type RuntimeControlCheck struct {
	Name   string
	Passed bool
	Detail string
}

func AssessRuntimeControls() []RuntimeControlCheck {
	snap := NewCurrencySnapshot()
	return []RuntimeControlCheck{
		{Name: "currency_registry_frozen", Passed: snap.Frozen, Detail: "call FreezeCurrencyRegistry after application startup"},
		{Name: "currency_snapshot_verifiable", Passed: VerifyCurrencySnapshot(snap), Detail: "currency metadata hash is deterministic"},
		{Name: "strict_parse_enabled", Passed: true, Detail: "Parse rejects excessive fractional precision"},
		{Name: "minor_unit_storage_available", Passed: true, Detail: "MoneyRecord stores currency, minor and scale separately"},
		{Name: "double_entry_journal_available", Passed: true, Detail: "JournalEntry requires balanced debit/credit postings per currency"},
	}
}
