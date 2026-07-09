-- Recommended relational schema fragments for host applications.
-- Adjust data types and constraints to your database engine.

CREATE TABLE money_journal_entries (
  seq BIGINT PRIMARY KEY,
  id VARCHAR(128) NOT NULL UNIQUE,
  idempotency_key VARCHAR(256) UNIQUE,
  external_ref VARCHAR(256),
  reverses_id VARCHAR(128),
  timestamp_utc TIMESTAMP NOT NULL,
  effective_at_utc TIMESTAMP NOT NULL,
  description TEXT,
  created_by VARCHAR(256),
  meta_hash CHAR(64) NOT NULL,
  prev_hash CHAR(64) NOT NULL,
  hash CHAR(64) NOT NULL UNIQUE,
  CHECK (seq > 0)
);

CREATE TABLE money_journal_postings (
  entry_id VARCHAR(128) NOT NULL,
  line_no INT NOT NULL,
  account_id VARCHAR(256) NOT NULL,
  side VARCHAR(6) NOT NULL CHECK (side IN ('debit', 'credit')),
  currency_code CHAR(3) NOT NULL,
  minor_amount BIGINT NOT NULL CHECK (minor_amount > 0),
  scale SMALLINT NOT NULL CHECK (scale BETWEEN 0 AND 18),
  PRIMARY KEY (entry_id, line_no),
  FOREIGN KEY (entry_id) REFERENCES money_journal_entries(id)
);

CREATE INDEX money_journal_postings_account_currency_idx
  ON money_journal_postings(account_id, currency_code);

CREATE TABLE money_reconciliation_reports (
  id VARCHAR(128) PRIMARY KEY,
  calculated_at_utc TIMESTAMP NOT NULL,
  ledger_head_hash CHAR(64) NOT NULL,
  currency_snapshot_hash CHAR(64) NOT NULL,
  report_hash CHAR(64) NOT NULL UNIQUE,
  status VARCHAR(32) NOT NULL
);

CREATE TABLE money_wallet_balances (
  wallet_id VARCHAR(128) NOT NULL,
  currency_code CHAR(3) NOT NULL,
  minor_amount BIGINT NOT NULL,
  scale SMALLINT NOT NULL CHECK (scale BETWEEN 0 AND 18),
  version BIGINT NOT NULL CHECK (version >= 0),
  updated_at_utc TIMESTAMP NOT NULL,
  PRIMARY KEY (wallet_id, currency_code)
);

CREATE TABLE money_wallet_idempotency (
  wallet_id VARCHAR(128) NOT NULL,
  idempotency_key VARCHAR(256) NOT NULL,
  mutation_hash CHAR(64) NOT NULL,
  result_hash CHAR(64) NOT NULL,
  created_at_utc TIMESTAMP NOT NULL,
  PRIMARY KEY (wallet_id, idempotency_key)
);

CREATE TABLE money_fx_rates (
  provider VARCHAR(128) NOT NULL,
  quote_id VARCHAR(256) NOT NULL,
  from_currency CHAR(3) NOT NULL,
  to_currency CHAR(3) NOT NULL,
  rate BIGINT NOT NULL CHECK (rate > 0),
  precision SMALLINT NOT NULL CHECK (precision BETWEEN 0 AND 18),
  received_at_utc TIMESTAMP NOT NULL,
  expires_at_utc TIMESTAMP,
  meta_hash CHAR(64) NOT NULL,
  PRIMARY KEY (provider, quote_id),
  UNIQUE (from_currency, to_currency, received_at_utc, provider, quote_id)
);

CREATE INDEX money_fx_rates_lookup_idx
  ON money_fx_rates(from_currency, to_currency, received_at_utc);

CREATE TABLE money_currency_reference (
  code VARCHAR(12) PRIMARY KEY,
  scale SMALLINT NOT NULL CHECK (scale BETWEEN 0 AND 18),
  symbol VARCHAR(32),
  name VARCHAR(128),
  effective_from_utc TIMESTAMP,
  effective_to_utc TIMESTAMP,
  snapshot_hash CHAR(64)
);
