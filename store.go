package money

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"sync"
	"time"
)

// WalletBalance is the canonical state record for a wallet/currency balance.
// Version is monotonically increased by WalletStore implementations after every mutation.
type WalletBalance struct {
	WalletID  string    `json:"wallet_id"`
	Balance   Money     `json:"balance"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   uint64    `json:"version"`
}

// WalletMutation describes an atomic balance change. All Deltas are applied as one unit.
// Use IdempotencyKey for externally retried operations such as payment callbacks.
type WalletMutation struct {
	WalletID        string    `json:"wallet_id"`
	IdempotencyKey  string    `json:"idempotency_key,omitempty"`
	Reason          string    `json:"reason,omitempty"`
	Actor           string    `json:"actor,omitempty"`
	AllowNegative   bool      `json:"allow_negative,omitempty"`
	Deltas          []Money   `json:"deltas"`
	MetaHash        AuditHash `json:"meta_hash"`
	EffectiveAt     time.Time `json:"effective_at,omitempty"`
	ExpectedVersion uint64    `json:"expected_version,omitempty"`
}

// WalletMutationResult returns the balances touched by a mutation.
type WalletMutationResult struct {
	Balances       []WalletBalance `json:"balances"`
	AlreadyApplied bool            `json:"already_applied"`
	MutationHash   AuditHash       `json:"mutation_hash"`
}

// WalletStore is the minimal persistent wallet-state contract.
// Implementations must apply WalletMutation atomically and must enforce idempotency keys.
type WalletStore interface {
	GetWalletBalance(ctx context.Context, walletID string, currency Currency) (WalletBalance, bool, error)
	ListWalletBalances(ctx context.Context, walletID string) ([]WalletBalance, error)
	ApplyWalletMutation(ctx context.Context, mutation WalletMutation) (WalletMutationResult, error)
}

// JournalStore persists double-entry journal entries.
type JournalStore interface {
	AppendJournalEntry(ctx context.Context, entry JournalEntry) (JournalEntry, error)
	AppendJournalEntryIdempotent(ctx context.Context, entry JournalEntry) (JournalEntry, error)
	ReverseJournalEntry(ctx context.Context, originalID, reversalID, description, createdBy string, meta []byte) (JournalEntry, error)
	GetJournalEntry(ctx context.Context, id string) (JournalEntry, bool, error)
	ListJournalEntries(ctx context.Context, afterSeq uint64, limit int) ([]JournalEntry, error)
	JournalHead(ctx context.Context) (AuditHash, error)
	JournalSize(ctx context.Context) (uint64, error)
}

// LedgerStore persists the lightweight money hash-chain ledger.
type LedgerStore interface {
	AppendLedgerValue(ctx context.Context, m Money, meta []byte) (LedgerEntry, error)
	AppendLedgerValueHashed(ctx context.Context, m Money, metaHash AuditHash) (LedgerEntry, error)
	ListLedgerEntries(ctx context.Context, afterSeq uint64, limit int) ([]LedgerEntry, error)
	LedgerHead(ctx context.Context) (AuditHash, error)
	LedgerSize(ctx context.Context) (uint64, error)
	VerifyLedger(ctx context.Context) (bool, error)
}

// FXRateRepository persists time-versioned FX rates.
type FXRateRepository interface {
	SetFXRate(ctx context.Context, rate FXRate) error
	GetFXRate(ctx context.Context, from, to Currency, at time.Time) (FXRate, bool, error)
	GetLatestFXRate(ctx context.Context, from, to Currency) (FXRate, bool, error)
}

// CurrencyRepository persists/reference-manages currency metadata.
type CurrencyRepository interface {
	RegisterCurrency(ctx context.Context, currency Currency) (Currency, error)
	GetCurrency(ctx context.Context, code string) (Currency, bool, error)
	ListCurrencies(ctx context.Context) ([]Currency, error)
	FreezeCurrencies(ctx context.Context) error
	CurrencySnapshot(ctx context.Context) (CurrencySnapshot, error)
}

// Store is the batteries-included package storage contract for wallets, ledgers,
// FX rates and currency reference data.
type Store interface {
	WalletStore
	JournalStore
	LedgerStore
	FXRateRepository
	CurrencyRepository
}

// StoredWallet is a wallet facade backed by a WalletStore.
type fxConverter interface {
	ConvertFXAt(m Money, to Currency, at time.Time, rounding RoundingMode) (Money, error)
}

type StoredWallet struct {
	id      string
	store   WalletStore
	fxStore fxConverter
}

func NewStoredWallet(id string, store WalletStore, fxStore fxConverter) (*StoredWallet, error) {
	if id == "" || store == nil {
		return nil, ErrInvalidFormat
	}
	return &StoredWallet{id: id, store: store, fxStore: fxStore}, nil
}

func (w *StoredWallet) ID() string { return w.id }

func (w *StoredWallet) Add(ctx context.Context, m Money, opts ...WalletMutationOption) error {
	_, err := w.Apply(ctx, m, opts...)
	return err
}

func (w *StoredWallet) Sub(ctx context.Context, m Money, opts ...WalletMutationOption) error {
	neg, err := m.NegChecked()
	if err != nil {
		return err
	}
	_, err = w.Apply(ctx, neg, opts...)
	return err
}

func (w *StoredWallet) Apply(ctx context.Context, delta Money, opts ...WalletMutationOption) (WalletMutationResult, error) {
	mutation := WalletMutation{WalletID: w.id, Deltas: []Money{delta}}
	for _, opt := range opts {
		if opt != nil {
			opt(&mutation)
		}
	}
	return w.store.ApplyWalletMutation(ctx, mutation)
}

func (w *StoredWallet) ApplyMany(ctx context.Context, deltas []Money, opts ...WalletMutationOption) (WalletMutationResult, error) {
	mutation := WalletMutation{WalletID: w.id, Deltas: cloneMoneySlice(deltas)}
	for _, opt := range opts {
		if opt != nil {
			opt(&mutation)
		}
	}
	return w.store.ApplyWalletMutation(ctx, mutation)
}

func (w *StoredWallet) Balance(ctx context.Context, currency Currency) (Money, error) {
	balance, ok, err := w.store.GetWalletBalance(ctx, w.id, currency)
	if err != nil {
		return Money{}, err
	}
	if !ok {
		return Money{currency: currency}, nil
	}
	return balance.Balance, nil
}

func (w *StoredWallet) Balances(ctx context.Context) ([]Money, error) {
	balances, err := w.store.ListWalletBalances(ctx, w.id)
	if err != nil {
		return nil, err
	}
	out := make([]Money, 0, len(balances))
	for _, b := range balances {
		out = append(out, b.Balance)
	}
	return out, nil
}

func (w *StoredWallet) TotalIn(ctx context.Context, currency Currency, rounding RoundingMode) (Money, error) {
	balances, err := w.Balances(ctx)
	if err != nil {
		return Money{}, err
	}
	total := Money{currency: currency}
	for _, balance := range balances {
		if sameCurrency(balance.currency, currency) {
			next, err := total.Add(balance)
			if err != nil {
				return Money{}, err
			}
			total = next
			continue
		}
		if w.fxStore == nil {
			return Money{}, ErrInvalidFXPath
		}
		converted, err := w.fxStore.ConvertFXAt(balance, currency, time.Now().UTC(), rounding)
		if err != nil {
			return Money{}, err
		}
		next, err := total.Add(converted)
		if err != nil {
			return Money{}, err
		}
		total = next
	}
	return total, nil
}

// WalletMutationOption customizes a StoredWallet mutation.
type WalletMutationOption func(*WalletMutation)

func WithWalletIdempotencyKey(key string) WalletMutationOption {
	return func(m *WalletMutation) { m.IdempotencyKey = key }
}

func WithWalletReason(reason string) WalletMutationOption {
	return func(m *WalletMutation) { m.Reason = reason }
}

func WithWalletActor(actor string) WalletMutationOption {
	return func(m *WalletMutation) { m.Actor = actor }
}

func WithWalletMeta(meta []byte) WalletMutationOption {
	return func(m *WalletMutation) { m.MetaHash = hashBytes(meta) }
}

func WithWalletMetaHash(hash AuditHash) WalletMutationOption {
	return func(m *WalletMutation) { m.MetaHash = hash }
}

func WithWalletAllowNegative(allow bool) WalletMutationOption {
	return func(m *WalletMutation) { m.AllowNegative = allow }
}

func WithWalletEffectiveAt(t time.Time) WalletMutationOption {
	return func(m *WalletMutation) { m.EffectiveAt = t }
}

func WithWalletExpectedVersion(version uint64) WalletMutationOption {
	return func(m *WalletMutation) { m.ExpectedVersion = version }
}

// MemoryStore is a concurrency-safe in-memory implementation of Store.
// It is production-useful for tests, single-node tools and as a reference implementation.
type MemoryStore struct {
	wallet     *MemoryWalletStore
	journal    *MemoryJournalStore
	ledger     *MemoryLedgerStore
	fx         *MemoryFXRateStore
	currencies *MemoryCurrencyStore
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		wallet:     NewMemoryWalletStore(),
		journal:    NewMemoryJournalStore(),
		ledger:     NewMemoryLedgerStore(),
		fx:         NewMemoryFXRateStore(),
		currencies: NewMemoryCurrencyStore(),
	}
}

func (s *MemoryStore) GetWalletBalance(ctx context.Context, walletID string, currency Currency) (WalletBalance, bool, error) {
	return s.wallet.GetWalletBalance(ctx, walletID, currency)
}
func (s *MemoryStore) ListWalletBalances(ctx context.Context, walletID string) ([]WalletBalance, error) {
	return s.wallet.ListWalletBalances(ctx, walletID)
}
func (s *MemoryStore) ApplyWalletMutation(ctx context.Context, mutation WalletMutation) (WalletMutationResult, error) {
	return s.wallet.ApplyWalletMutation(ctx, mutation)
}
func (s *MemoryStore) AppendJournalEntry(ctx context.Context, entry JournalEntry) (JournalEntry, error) {
	return s.journal.AppendJournalEntry(ctx, entry)
}
func (s *MemoryStore) AppendJournalEntryIdempotent(ctx context.Context, entry JournalEntry) (JournalEntry, error) {
	return s.journal.AppendJournalEntryIdempotent(ctx, entry)
}
func (s *MemoryStore) ReverseJournalEntry(ctx context.Context, originalID, reversalID, description, createdBy string, meta []byte) (JournalEntry, error) {
	return s.journal.ReverseJournalEntry(ctx, originalID, reversalID, description, createdBy, meta)
}
func (s *MemoryStore) GetJournalEntry(ctx context.Context, id string) (JournalEntry, bool, error) {
	return s.journal.GetJournalEntry(ctx, id)
}
func (s *MemoryStore) ListJournalEntries(ctx context.Context, afterSeq uint64, limit int) ([]JournalEntry, error) {
	return s.journal.ListJournalEntries(ctx, afterSeq, limit)
}
func (s *MemoryStore) JournalHead(ctx context.Context) (AuditHash, error) {
	return s.journal.JournalHead(ctx)
}
func (s *MemoryStore) JournalSize(ctx context.Context) (uint64, error) {
	return s.journal.JournalSize(ctx)
}
func (s *MemoryStore) AppendLedgerValue(ctx context.Context, m Money, meta []byte) (LedgerEntry, error) {
	return s.ledger.AppendLedgerValue(ctx, m, meta)
}
func (s *MemoryStore) AppendLedgerValueHashed(ctx context.Context, m Money, metaHash AuditHash) (LedgerEntry, error) {
	return s.ledger.AppendLedgerValueHashed(ctx, m, metaHash)
}
func (s *MemoryStore) ListLedgerEntries(ctx context.Context, afterSeq uint64, limit int) ([]LedgerEntry, error) {
	return s.ledger.ListLedgerEntries(ctx, afterSeq, limit)
}
func (s *MemoryStore) LedgerHead(ctx context.Context) (AuditHash, error) {
	return s.ledger.LedgerHead(ctx)
}
func (s *MemoryStore) LedgerSize(ctx context.Context) (uint64, error) {
	return s.ledger.LedgerSize(ctx)
}
func (s *MemoryStore) VerifyLedger(ctx context.Context) (bool, error) {
	return s.ledger.VerifyLedger(ctx)
}
func (s *MemoryStore) SetFXRate(ctx context.Context, rate FXRate) error {
	return s.fx.SetFXRate(ctx, rate)
}
func (s *MemoryStore) GetFXRate(ctx context.Context, from, to Currency, at time.Time) (FXRate, bool, error) {
	return s.fx.GetFXRate(ctx, from, to, at)
}
func (s *MemoryStore) GetLatestFXRate(ctx context.Context, from, to Currency) (FXRate, bool, error) {
	return s.fx.GetLatestFXRate(ctx, from, to)
}

func (s *MemoryStore) ConvertFXAt(m Money, to Currency, at time.Time, rounding RoundingMode) (Money, error) {
	return s.fx.ConvertFXAt(m, to, at, rounding)
}
func (s *MemoryStore) RegisterCurrency(ctx context.Context, currency Currency) (Currency, error) {
	return s.currencies.RegisterCurrency(ctx, currency)
}
func (s *MemoryStore) GetCurrency(ctx context.Context, code string) (Currency, bool, error) {
	return s.currencies.GetCurrency(ctx, code)
}
func (s *MemoryStore) ListCurrencies(ctx context.Context) ([]Currency, error) {
	return s.currencies.ListCurrencies(ctx)
}
func (s *MemoryStore) FreezeCurrencies(ctx context.Context) error {
	return s.currencies.FreezeCurrencies(ctx)
}
func (s *MemoryStore) CurrencySnapshot(ctx context.Context) (CurrencySnapshot, error) {
	return s.currencies.CurrencySnapshot(ctx)
}

// MemoryWalletStore implements WalletStore with atomic, idempotent in-memory updates.
type MemoryWalletStore struct {
	mu          sync.Mutex
	balances    map[string]map[string]WalletBalance
	idempotency map[string]walletMutationRecord
}

type walletMutationRecord struct {
	fingerprint AuditHash
	result      WalletMutationResult
}

func NewMemoryWalletStore() *MemoryWalletStore {
	return &MemoryWalletStore{
		balances:    make(map[string]map[string]WalletBalance),
		idempotency: make(map[string]walletMutationRecord),
	}
}

func (s *MemoryWalletStore) GetWalletBalance(ctx context.Context, walletID string, currency Currency) (WalletBalance, bool, error) {
	if err := ctxErr(ctx); err != nil {
		return WalletBalance{}, false, err
	}
	if walletID == "" || validateCurrency(currency) != nil {
		return WalletBalance{}, false, ErrInvalidFormat
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byCurrency := s.balances[walletID]
	if byCurrency == nil {
		return WalletBalance{}, false, nil
	}
	balance, ok := byCurrency[currency.Code]
	if !ok {
		return WalletBalance{}, false, nil
	}
	if !sameCurrency(balance.Balance.currency, currency) {
		return WalletBalance{}, false, ErrCurrencyMismatch
	}
	return balance, true, nil
}

func (s *MemoryWalletStore) ListWalletBalances(ctx context.Context, walletID string) ([]WalletBalance, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	if walletID == "" {
		return nil, ErrInvalidFormat
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byCurrency := s.balances[walletID]
	out := make([]WalletBalance, 0, len(byCurrency))
	for _, balance := range byCurrency {
		out = append(out, balance)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Balance.currency.Code < out[j].Balance.currency.Code })
	return out, nil
}

func (s *MemoryWalletStore) ApplyWalletMutation(ctx context.Context, mutation WalletMutation) (WalletMutationResult, error) {
	if err := ctxErr(ctx); err != nil {
		return WalletMutationResult{}, err
	}
	if err := validateWalletMutation(mutation); err != nil {
		return WalletMutationResult{}, err
	}
	fp := walletMutationFingerprint(mutation)
	idemKey := walletIdempotencyKey(mutation.WalletID, mutation.IdempotencyKey)

	s.mu.Lock()
	defer s.mu.Unlock()
	if mutation.IdempotencyKey != "" {
		if rec, ok := s.idempotency[idemKey]; ok {
			if rec.fingerprint != fp {
				return WalletMutationResult{}, ErrIdempotencyConflict
			}
			out := cloneWalletMutationResult(rec.result)
			out.AlreadyApplied = true
			return out, nil
		}
	}
	byCurrency := s.balances[mutation.WalletID]
	if byCurrency == nil {
		byCurrency = make(map[string]WalletBalance)
		s.balances[mutation.WalletID] = byCurrency
	}
	changes, err := aggregateDeltas(mutation.Deltas)
	if err != nil {
		return WalletMutationResult{}, err
	}
	touched := make([]WalletBalance, 0, len(changes))
	now := time.Now().UTC()
	if !mutation.EffectiveAt.IsZero() {
		now = mutation.EffectiveAt.UTC()
	}
	keys := make([]string, 0, len(changes))
	for k := range changes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, code := range keys {
		delta := changes[code]
		current := byCurrency[code]
		if current.Balance.currency.Code == "" {
			current = WalletBalance{WalletID: mutation.WalletID, Balance: Money{currency: delta.currency}}
		}
		if mutation.ExpectedVersion > 0 && current.Version != mutation.ExpectedVersion {
			return WalletMutationResult{}, ErrVersionConflict
		}
		next, err := current.Balance.Add(delta)
		if err != nil {
			return WalletMutationResult{}, err
		}
		if next.IsNegative() && !mutation.AllowNegative {
			return WalletMutationResult{}, ErrInsufficientFunds
		}
		current.Balance = next
		current.UpdatedAt = now
		current.Version++
		byCurrency[code] = current
		touched = append(touched, current)
	}
	result := WalletMutationResult{Balances: touched, MutationHash: fp}
	if mutation.IdempotencyKey != "" {
		s.idempotency[idemKey] = walletMutationRecord{fingerprint: fp, result: cloneWalletMutationResult(result)}
	}
	return result, nil
}

// MemoryJournalStore implements JournalStore using JournalLedger.
type MemoryJournalStore struct{ ledger *JournalLedger }

func NewMemoryJournalStore() *MemoryJournalStore {
	return &MemoryJournalStore{ledger: NewJournalLedger()}
}

func (s *MemoryJournalStore) AppendJournalEntry(ctx context.Context, entry JournalEntry) (JournalEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return JournalEntry{}, err
	}
	return s.ledger.Append(entry)
}
func (s *MemoryJournalStore) AppendJournalEntryIdempotent(ctx context.Context, entry JournalEntry) (JournalEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return JournalEntry{}, err
	}
	return s.ledger.AppendIdempotent(entry)
}
func (s *MemoryJournalStore) ReverseJournalEntry(ctx context.Context, originalID, reversalID, description, createdBy string, meta []byte) (JournalEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return JournalEntry{}, err
	}
	return s.ledger.Reverse(originalID, reversalID, description, createdBy, meta)
}
func (s *MemoryJournalStore) GetJournalEntry(ctx context.Context, id string) (JournalEntry, bool, error) {
	if err := ctxErr(ctx); err != nil {
		return JournalEntry{}, false, err
	}
	e, ok := s.ledger.Entry(id)
	return e, ok, nil
}
func (s *MemoryJournalStore) ListJournalEntries(ctx context.Context, afterSeq uint64, limit int) ([]JournalEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	entries := s.ledger.Entries()
	out := make([]JournalEntry, 0, len(entries))
	for _, e := range entries {
		if e.Seq > afterSeq {
			out = append(out, e)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}
func (s *MemoryJournalStore) JournalHead(ctx context.Context) (AuditHash, error) {
	if err := ctxErr(ctx); err != nil {
		return AuditHash{}, err
	}
	return s.ledger.Head(), nil
}
func (s *MemoryJournalStore) JournalSize(ctx context.Context) (uint64, error) {
	if err := ctxErr(ctx); err != nil {
		return 0, err
	}
	return s.ledger.Size(), nil
}

// MemoryLedgerStore implements LedgerStore.
type MemoryLedgerStore struct {
	mu      sync.Mutex
	ledger  Ledger
	entries []LedgerEntry
}

func NewMemoryLedgerStore() *MemoryLedgerStore { return &MemoryLedgerStore{} }

func (s *MemoryLedgerStore) AppendLedgerValue(ctx context.Context, m Money, meta []byte) (LedgerEntry, error) {
	return s.AppendLedgerValueHashed(ctx, m, hashBytes(meta))
}
func (s *MemoryLedgerStore) AppendLedgerValueHashed(ctx context.Context, m Money, metaHash AuditHash) (LedgerEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return LedgerEntry{}, err
	}
	if err := validateCurrency(m.currency); err != nil {
		return LedgerEntry{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next, entry := s.ledger.AppendHashed(m, metaHash)
	s.ledger = next
	s.entries = append(s.entries, entry)
	return entry, nil
}
func (s *MemoryLedgerStore) ListLedgerEntries(ctx context.Context, afterSeq uint64, limit int) ([]LedgerEntry, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]LedgerEntry, 0, len(s.entries))
	for _, e := range s.entries {
		if e.Seq > afterSeq {
			out = append(out, e)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}
func (s *MemoryLedgerStore) LedgerHead(ctx context.Context) (AuditHash, error) {
	if err := ctxErr(ctx); err != nil {
		return AuditHash{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ledger.Head(), nil
}
func (s *MemoryLedgerStore) LedgerSize(ctx context.Context) (uint64, error) {
	if err := ctxErr(ctx); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ledger.Size(), nil
}
func (s *MemoryLedgerStore) VerifyLedger(ctx context.Context) (bool, error) {
	if err := ctxErr(ctx); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entries := append([]LedgerEntry(nil), s.entries...)
	return VerifyLedger(entries), nil
}

// MemoryFXRateStore adapts FXRateStore to FXRateRepository.
type MemoryFXRateStore struct{ store *FXRateStore }

func NewMemoryFXRateStore() *MemoryFXRateStore { return &MemoryFXRateStore{store: NewFXRateStore()} }
func (s *MemoryFXRateStore) SetFXRate(ctx context.Context, rate FXRate) error {
	if err := ctxErr(ctx); err != nil {
		return err
	}
	return s.store.SetRate(rate)
}
func (s *MemoryFXRateStore) GetFXRate(ctx context.Context, from, to Currency, at time.Time) (FXRate, bool, error) {
	if err := ctxErr(ctx); err != nil {
		return FXRate{}, false, err
	}
	rate, ok := s.store.GetRate(from, to, at)
	return rate, ok, nil
}
func (s *MemoryFXRateStore) GetLatestFXRate(ctx context.Context, from, to Currency) (FXRate, bool, error) {
	if err := ctxErr(ctx); err != nil {
		return FXRate{}, false, err
	}
	rate, ok := s.store.GetLatestRate(from, to)
	return rate, ok, nil
}
func (s *MemoryFXRateStore) FXRateStore() *FXRateStore { return s.store }

func (s *MemoryFXRateStore) ConvertFXAt(m Money, to Currency, at time.Time, rounding RoundingMode) (Money, error) {
	return s.store.ConvertFXAt(m, to, at, rounding)
}

// MemoryCurrencyStore adapts the package currency registry to CurrencyRepository.
type MemoryCurrencyStore struct{}

func NewMemoryCurrencyStore() *MemoryCurrencyStore { return &MemoryCurrencyStore{} }
func (s *MemoryCurrencyStore) RegisterCurrency(ctx context.Context, currency Currency) (Currency, error) {
	if err := ctxErr(ctx); err != nil {
		return Currency{}, err
	}
	return RegisterCurrencyFullStrict(currency.Code, currency.Symbol, currency.Name, currency.Decimals)
}
func (s *MemoryCurrencyStore) GetCurrency(ctx context.Context, code string) (Currency, bool, error) {
	if err := ctxErr(ctx); err != nil {
		return Currency{}, false, err
	}
	c, ok := GetCurrency(code)
	return c, ok, nil
}
func (s *MemoryCurrencyStore) ListCurrencies(ctx context.Context) ([]Currency, error) {
	if err := ctxErr(ctx); err != nil {
		return nil, err
	}
	registryMu.RLock()
	out := make([]Currency, 0, len(registry))
	for _, c := range registry {
		out = append(out, c)
	}
	registryMu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out, nil
}
func (s *MemoryCurrencyStore) FreezeCurrencies(ctx context.Context) error {
	if err := ctxErr(ctx); err != nil {
		return err
	}
	FreezeCurrencyRegistry()
	return nil
}
func (s *MemoryCurrencyStore) CurrencySnapshot(ctx context.Context) (CurrencySnapshot, error) {
	if err := ctxErr(ctx); err != nil {
		return CurrencySnapshot{}, err
	}
	return NewCurrencySnapshot(), nil
}

func validateWalletMutation(m WalletMutation) error {
	if m.WalletID == "" || len(m.Deltas) == 0 {
		return ErrInvalidFormat
	}
	for _, delta := range m.Deltas {
		if err := validateCurrency(delta.currency); err != nil {
			return err
		}
		if delta.amount == 0 {
			return ErrInvalidAmount
		}
	}
	return nil
}

func aggregateDeltas(deltas []Money) (map[string]Money, error) {
	out := make(map[string]Money, len(deltas))
	for _, delta := range deltas {
		cur := out[delta.currency.Code]
		if cur.currency.Code == "" {
			out[delta.currency.Code] = delta
			continue
		}
		next, err := cur.Add(delta)
		if err != nil {
			return nil, err
		}
		out[delta.currency.Code] = next
	}
	return out, nil
}

func walletIdempotencyKey(walletID, key string) string { return walletID + "\x00" + key }

func walletMutationFingerprint(m WalletMutation) AuditHash {
	h := sha256.New()
	h.Write([]byte(m.WalletID))
	h.Write([]byte{0})
	h.Write([]byte(m.IdempotencyKey))
	h.Write([]byte{0})
	h.Write([]byte(m.Reason))
	h.Write([]byte{0})
	h.Write([]byte(m.Actor))
	h.Write([]byte{0})
	h.Write(m.MetaHash[:])
	if m.AllowNegative {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	if m.ExpectedVersion > 0 {
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], m.ExpectedVersion)
		h.Write(buf[:])
	}
	deltas := cloneMoneySlice(m.Deltas)
	sort.Slice(deltas, func(i, j int) bool {
		if deltas[i].currency.Code != deltas[j].currency.Code {
			return deltas[i].currency.Code < deltas[j].currency.Code
		}
		if deltas[i].currency.Decimals != deltas[j].currency.Decimals {
			return deltas[i].currency.Decimals < deltas[j].currency.Decimals
		}
		return deltas[i].amount < deltas[j].amount
	})
	var buf [16]byte
	for _, d := range deltas {
		h.Write([]byte(d.currency.Code))
		h.Write([]byte{0, byte(d.currency.Decimals)})
		binary.BigEndian.PutUint64(buf[:8], uint64(d.amount))
		h.Write(buf[:8])
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}

func cloneMoneySlice(in []Money) []Money {
	if len(in) == 0 {
		return nil
	}
	out := make([]Money, len(in))
	copy(out, in)
	return out
}

func cloneWalletMutationResult(in WalletMutationResult) WalletMutationResult {
	out := in
	if len(in.Balances) > 0 {
		out.Balances = make([]WalletBalance, len(in.Balances))
		copy(out.Balances, in.Balances)
	}
	return out
}

func ctxErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
