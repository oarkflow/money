package money

import (
	"crypto/sha256"
	"encoding/binary"
)

// AuditHash is the immutable fingerprint for ledger entries (SHA-256).
type AuditHash [32]byte

// LedgerEntry is append-only and cryptographically sealed.
type LedgerEntry struct {
	Hash     AuditHash
	PrevHash AuditHash
	MetaHash AuditHash
	Seq      uint64
	Value    Money
}

// Ledger is a lightweight immutable hash chain. Value semantics keep it copy-on-write.
type Ledger struct {
	head AuditHash
	seq  uint64
}

// NewLedger initializes an empty ledger.
func NewLedger() Ledger { return Ledger{} }

// Head returns the current chain head.
func (l Ledger) Head() AuditHash { return l.head }

// Size returns the committed length.
func (l Ledger) Size() uint64 { return l.seq }

// Append returns the next ledger alongside the sealed entry. The original ledger stays untouched.
func (l Ledger) Append(m Money, meta []byte) (Ledger, LedgerEntry) {
	return l.AppendHashed(m, hashBytes(meta))
}

// AppendHashed skips the metadata hashing step when callers pre-seal meta.
func (l Ledger) AppendHashed(m Money, metaHash AuditHash) (Ledger, LedgerEntry) {
	seq := l.seq + 1
	hash := sealLedgerHashedFast(l.head, metaHash, m.currency.Code, m.amount, m.currency.Decimals, seq)

	entry := LedgerEntry{
		Hash:     hash,
		PrevHash: l.head,
		MetaHash: metaHash,
		Seq:      seq,
		Value:    m,
	}
	next := Ledger{head: hash, seq: seq}
	return next, entry
}

// Verify ensures the entry matches the provided predecessor hash.

func (e LedgerEntry) Verify(prev AuditHash) bool {
	sealed := sealLedgerHashedFast(prev, e.MetaHash, e.Value.currency.Code, e.Value.amount, e.Value.currency.Decimals, e.Seq)
	return e.PrevHash == prev && e.Hash == sealed
}

// VerifyLedger walks the chain and validates every link.
func VerifyLedger(entries []LedgerEntry) bool {
	var prev AuditHash
	var seq uint64
	for _, entry := range entries {
		if entry.Seq != seq+1 {
			return false
		}
		if !entry.Verify(prev) {
			return false
		}
		prev = entry.Hash
		seq = entry.Seq
	}
	return true
}

const ledgerPayloadSize = 32*3 + 8 + 1 + 8

func sealLedger(prev AuditHash, meta AuditHash, m Money, seq uint64) AuditHash {
	return sealLedgerHashedFast(prev, meta, m.currency.Code, m.amount, m.currency.Decimals, seq)
}

func sealLedgerHashedFast(
	prev AuditHash,
	meta AuditHash,
	currCode string,
	amount int64,
	decimals int8,
	seq uint64,
) AuditHash {
	var buf [128]byte
	offset := 0

	offset += copy(buf[offset:], prev[:])
	offset += copy(buf[offset:], meta[:])
	offset += copy(buf[offset:], currCode)

	binary.BigEndian.PutUint64(buf[offset:], uint64(amount))
	offset += 8
	buf[offset] = byte(decimals)
	offset++
	binary.BigEndian.PutUint64(buf[offset:], seq)
	offset += 8

	return sha256.Sum256(buf[:offset])
}

func hashBytes(b []byte) AuditHash {
	if len(b) == 0 {
		return AuditHash{}
	}
	return sha256.Sum256(b)
}
