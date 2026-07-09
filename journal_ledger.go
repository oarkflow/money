package money

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"sync"
	"time"
)

type PostingSide int8

const (
	Debit PostingSide = iota + 1
	Credit
)

type Posting struct {
	AccountID string
	Side      PostingSide
	Amount    Money
}

type JournalEntry struct {
	ID             string
	IdempotencyKey string
	ExternalRef    string
	Timestamp      time.Time
	EffectiveAt    time.Time
	Description    string
	CreatedBy      string
	Postings       []Posting
	MetaHash       AuditHash
	PrevHash       AuditHash
	Hash           AuditHash
	Seq            uint64
	ReversesID     string
}

type idempotencyRecord struct {
	fingerprint AuditHash
	entry       JournalEntry
}

type JournalLedger struct {
	mu          sync.Mutex
	head        AuditHash
	seq         uint64
	seen        map[string]struct{}
	entries     map[string]JournalEntry
	ordered     []JournalEntry
	idempotency map[string]idempotencyRecord
	reversed    map[string]string
}

func NewJournalLedger() *JournalLedger {
	return &JournalLedger{
		seen:        make(map[string]struct{}),
		entries:     make(map[string]JournalEntry),
		idempotency: make(map[string]idempotencyRecord),
		reversed:    make(map[string]string),
	}
}

func (l *JournalLedger) Head() AuditHash {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.head
}

func (l *JournalLedger) Size() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.seq
}

func (l *JournalLedger) Entries() []JournalEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]JournalEntry, len(l.ordered))
	for i := range l.ordered {
		out[i] = cloneJournalEntry(l.ordered[i])
	}
	return out
}

func (l *JournalLedger) Entry(id string) (JournalEntry, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[id]
	if !ok {
		return JournalEntry{}, false
	}
	return cloneJournalEntry(e), true
}

func (l *JournalLedger) Append(entry JournalEntry) (JournalEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.appendLocked(entry, false, AuditHash{})
}

func (l *JournalLedger) AppendIdempotent(entry JournalEntry) (JournalEntry, error) {
	if entry.IdempotencyKey == "" {
		return JournalEntry{}, ErrInvalidFormat
	}
	fp := journalBusinessFingerprint(entry)
	l.mu.Lock()
	defer l.mu.Unlock()
	if rec, ok := l.idempotency[entry.IdempotencyKey]; ok {
		if rec.fingerprint != fp {
			return JournalEntry{}, ErrIdempotencyConflict
		}
		return rec.entry, nil
	}
	return l.appendLocked(entry, true, fp)
}

func (l *JournalLedger) Reverse(originalID, reversalID, description, createdBy string, meta []byte) (JournalEntry, error) {
	l.mu.Lock()
	original, ok := l.entries[originalID]
	already := l.reversed[originalID]
	l.mu.Unlock()
	if !ok {
		return JournalEntry{}, ErrInvalidFormat
	}
	if already != "" {
		return JournalEntry{}, ErrAlreadyReversed
	}
	postings := make([]Posting, len(original.Postings))
	for i, p := range original.Postings {
		postings[i] = p
		if p.Side == Debit {
			postings[i].Side = Credit
		} else {
			postings[i].Side = Debit
		}
	}
	return l.Append(JournalEntry{
		ID:          reversalID,
		ExternalRef: original.ExternalRef,
		Timestamp:   time.Now().UTC(),
		EffectiveAt: original.EffectiveAt,
		Description: description,
		CreatedBy:   createdBy,
		Postings:    postings,
		MetaHash:    hashBytes(meta),
		ReversesID:  originalID,
	})
}

func (l *JournalLedger) appendLocked(entry JournalEntry, idem bool, idemFingerprint AuditHash) (JournalEntry, error) {
	entry = cloneJournalEntry(entry)
	if entry.ID == "" {
		return JournalEntry{}, ErrInvalidFormat
	}
	if err := ValidateJournalEntry(entry); err != nil {
		return JournalEntry{}, err
	}
	if _, ok := l.seen[entry.ID]; ok {
		return JournalEntry{}, ErrDuplicateEntry
	}
	if entry.ReversesID != "" {
		if _, ok := l.entries[entry.ReversesID]; !ok {
			return JournalEntry{}, ErrInvalidFormat
		}
		if l.reversed[entry.ReversesID] != "" {
			return JournalEntry{}, ErrAlreadyReversed
		}
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	if entry.EffectiveAt.IsZero() {
		entry.EffectiveAt = entry.Timestamp
	}
	entry.Seq = l.seq + 1
	entry.PrevHash = l.head
	entry.Hash = sealJournalEntry(entry)
	l.seq = entry.Seq
	l.head = entry.Hash
	l.seen[entry.ID] = struct{}{}
	stored := cloneJournalEntry(entry)
	l.entries[entry.ID] = stored
	l.ordered = append(l.ordered, stored)
	if entry.ReversesID != "" {
		l.reversed[entry.ReversesID] = entry.ID
	}
	if idem {
		l.idempotency[entry.IdempotencyKey] = idempotencyRecord{fingerprint: idemFingerprint, entry: stored}
	}
	return entry, nil
}

func ValidateJournalEntry(entry JournalEntry) error {
	if entry.ID == "" || len(entry.Postings) < 2 {
		return ErrInvalidFormat
	}
	type totals struct {
		currency Currency
		debit    int64
		credit   int64
	}
	byCurrency := make(map[string]totals, 2)
	for _, p := range entry.Postings {
		if p.AccountID == "" || p.Amount.currency.Code == "" {
			return ErrInvalidFormat
		}
		if p.Amount.amount <= 0 {
			return ErrInvalidAmount
		}
		if p.Side != Debit && p.Side != Credit {
			return ErrInvalidFormat
		}
		if err := validateCurrency(p.Amount.currency); err != nil {
			return err
		}
		key := p.Amount.currency.Code
		t := byCurrency[key]
		if t.currency.Code == "" {
			t.currency = p.Amount.currency
		} else if !sameCurrency(t.currency, p.Amount.currency) {
			return ErrCurrencyMismatch
		}
		if p.Side == Debit {
			if overflowAdd(t.debit, p.Amount.amount) {
				return ErrOverflow
			}
			t.debit += p.Amount.amount
		} else {
			if overflowAdd(t.credit, p.Amount.amount) {
				return ErrOverflow
			}
			t.credit += p.Amount.amount
		}
		byCurrency[key] = t
	}
	for _, t := range byCurrency {
		if t.debit != t.credit {
			return ErrInvalidAmount
		}
	}
	return nil
}

func VerifyJournalChain(entries []JournalEntry) bool {
	var prev AuditHash
	var seq uint64
	seen := make(map[string]struct{}, len(entries))
	reversed := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		if e.ID == "" || e.Seq != seq+1 || e.PrevHash != prev {
			return false
		}
		if _, ok := seen[e.ID]; ok {
			return false
		}
		if e.ReversesID != "" {
			if _, ok := seen[e.ReversesID]; !ok {
				return false
			}
			if _, ok := reversed[e.ReversesID]; ok {
				return false
			}
			reversed[e.ReversesID] = struct{}{}
		}
		if ValidateJournalEntry(e) != nil || e.Hash != sealJournalEntry(e) {
			return false
		}
		seen[e.ID] = struct{}{}
		prev = e.Hash
		seq = e.Seq
	}
	return true
}

func JournalTrialBalance(entries []JournalEntry) (map[string]struct{ Debit, Credit Money }, error) {
	out := make(map[string]struct{ Debit, Credit Money })
	for _, e := range entries {
		if err := ValidateJournalEntry(e); err != nil {
			return nil, err
		}
		for _, p := range e.Postings {
			key := p.Amount.currency.Code
			t := out[key]
			if t.Debit.currency.Code == "" {
				t.Debit = Money{currency: p.Amount.currency}
				t.Credit = Money{currency: p.Amount.currency}
			}
			if p.Side == Debit {
				next, err := t.Debit.Add(p.Amount)
				if err != nil {
					return nil, err
				}
				t.Debit = next
			} else {
				next, err := t.Credit.Add(p.Amount)
				if err != nil {
					return nil, err
				}
				t.Credit = next
			}
			out[key] = t
		}
	}
	return out, nil
}

func JournalAccountBalances(entries []JournalEntry) (map[string]Money, error) {
	out := make(map[string]Money)
	for _, e := range entries {
		if err := ValidateJournalEntry(e); err != nil {
			return nil, err
		}
		for _, p := range e.Postings {
			key := p.AccountID + ":" + p.Amount.currency.Code
			cur := out[key]
			if cur.currency.Code == "" {
				cur = Money{currency: p.Amount.currency}
			}
			amt := p.Amount
			if p.Side == Credit {
				var err error
				amt, err = amt.NegChecked()
				if err != nil {
					return nil, err
				}
			}
			next, err := cur.Add(amt)
			if err != nil {
				return nil, err
			}
			out[key] = next
		}
	}
	return out, nil
}

func journalBusinessFingerprint(e JournalEntry) AuditHash {
	e.PrevHash = AuditHash{}
	e.Hash = AuditHash{}
	e.Seq = 0
	// Idempotent retries may omit timestamps; the business content still must match.
	e.Timestamp = time.Time{}
	e.EffectiveAt = time.Time{}
	return sealJournalEntry(e)
}

func sealJournalEntry(e JournalEntry) AuditHash {
	h := sha256.New()
	h.Write(e.PrevHash[:])
	h.Write(e.MetaHash[:])
	var buf [16]byte
	binary.BigEndian.PutUint64(buf[:8], e.Seq)
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(e.Timestamp.UnixNano()))
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(e.EffectiveAt.UnixNano()))
	h.Write(buf[:8])
	h.Write([]byte(e.ID))
	h.Write([]byte{0})
	h.Write([]byte(e.IdempotencyKey))
	h.Write([]byte{0})
	h.Write([]byte(e.ExternalRef))
	h.Write([]byte{0})
	h.Write([]byte(e.Description))
	h.Write([]byte{0})
	h.Write([]byte(e.CreatedBy))
	h.Write([]byte{0})
	h.Write([]byte(e.ReversesID))
	h.Write([]byte{0})
	postings := append([]Posting(nil), e.Postings...)
	sort.SliceStable(postings, func(i, j int) bool {
		if postings[i].AccountID != postings[j].AccountID {
			return postings[i].AccountID < postings[j].AccountID
		}
		if postings[i].Amount.currency.Code != postings[j].Amount.currency.Code {
			return postings[i].Amount.currency.Code < postings[j].Amount.currency.Code
		}
		if postings[i].Side != postings[j].Side {
			return postings[i].Side < postings[j].Side
		}
		return postings[i].Amount.amount < postings[j].Amount.amount
	})
	for _, p := range postings {
		h.Write([]byte(p.AccountID))
		h.Write([]byte{0, byte(p.Side)})
		h.Write([]byte(p.Amount.currency.Code))
		h.Write([]byte{byte(p.Amount.currency.Decimals)})
		binary.BigEndian.PutUint64(buf[:8], uint64(p.Amount.amount))
		h.Write(buf[:8])
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}

func cloneJournalEntry(e JournalEntry) JournalEntry {
	if len(e.Postings) > 0 {
		p := make([]Posting, len(e.Postings))
		copy(p, e.Postings)
		e.Postings = p
	}
	return e
}
