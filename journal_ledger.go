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
	ID          string
	Timestamp   time.Time
	Description string
	Postings    []Posting
	MetaHash    AuditHash
	PrevHash    AuditHash
	Hash        AuditHash
	Seq         uint64
}

type JournalLedger struct {
	mu   sync.Mutex
	head AuditHash
	seq  uint64
	seen map[string]struct{}
}

func NewJournalLedger() *JournalLedger {
	return &JournalLedger{seen: make(map[string]struct{})}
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

func (l *JournalLedger) Append(entry JournalEntry) (JournalEntry, error) {
	if entry.ID == "" {
		return JournalEntry{}, ErrInvalidFormat
	}
	if err := ValidateJournalEntry(entry); err != nil {
		return JournalEntry{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.seen[entry.ID]; ok {
		return JournalEntry{}, ErrInvalidAmount
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	entry.Seq = l.seq + 1
	entry.PrevHash = l.head
	entry.Hash = sealJournalEntry(entry)
	l.seq = entry.Seq
	l.head = entry.Hash
	l.seen[entry.ID] = struct{}{}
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
		if p.Amount.amount < 0 {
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
	for _, e := range entries {
		if e.ID == "" || e.Seq != seq+1 || e.PrevHash != prev {
			return false
		}
		if _, ok := seen[e.ID]; ok {
			return false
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

func sealJournalEntry(e JournalEntry) AuditHash {
	h := sha256.New()
	h.Write(e.PrevHash[:])
	h.Write(e.MetaHash[:])
	var buf [16]byte
	binary.BigEndian.PutUint64(buf[:8], e.Seq)
	h.Write(buf[:8])
	binary.BigEndian.PutUint64(buf[:8], uint64(e.Timestamp.UnixNano()))
	h.Write(buf[:8])
	h.Write([]byte(e.ID))
	h.Write([]byte{0})
	h.Write([]byte(e.Description))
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
		h.Write([]byte{byte(p.Side)})
		h.Write([]byte(p.Amount.currency.Code))
		h.Write([]byte{byte(p.Amount.currency.Decimals)})
		binary.BigEndian.PutUint64(buf[:8], uint64(p.Amount.amount))
		h.Write(buf[:8])
	}
	var out AuditHash
	copy(out[:], h.Sum(nil))
	return out
}
