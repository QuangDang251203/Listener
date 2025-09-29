-- Database: offchain

-- DROP DATABASE IF EXISTS offchain;

CREATE DATABASE offchain
    WITH
    OWNER = postgres
    ENCODING = 'UTF8'
    LC_COLLATE = 'en_US.UTF-8'
    LC_CTYPE = 'en_US.UTF-8'
    TABLESPACE = pg_default
    CONNECTION LIMIT = -1
    IS_TEMPLATE = False;

CREATE TABLE accounts(
	id BIGSERIAL,
	address TEXT UNIQUE,
	label TEXT,
	created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);


CREATE TABLE transactions(
	id BIGSERIAL,
	tx_hash TEXT UNIQUE,
	from_addr TEXT,
	to_addr TEXT,
	nonce BIGINT,
	value NUMERIC,
	data TEXT,
	gas_limit BIGINT,
	gas_price BIGINT,
	status TEXT,
	created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE tx_attempts(
  id BIGSERIAL PRIMARY KEY,
  tx_hash TEXT,
  attempt_number INT,
  raw_tx TEXT,
  submitted_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  node_response JSONB	
);
CREATE TABLE receipts (
  id BIGSERIAL PRIMARY KEY,
  tx_hash TEXT UNIQUE,
  block_number BIGINT,
  status_bool BOOLEAN,
  raw_receipt JSONB,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
CREATE TABLE IF NOT EXISTS events (
  id BIGSERIAL PRIMARY KEY,
  tx_hash TEXT,
  block_number BIGINT,
  log_index INT,
  contract_addr TEXT,
  topic0 TEXT,
  indexed_args JSONB,
  data JSONB,
  removed BOOLEAN DEFAULT False,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE (tx_hash, block_number, log_index)
);
CREATE TABLE indexer_state (
  chain_name TEXT PRIMARY KEY,
  last_processed_block BIGINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMPTZ DEFAULT now()
);


CREATE INDEX IF NOT EXISTS idx_events_contract_block ON events (contract_addr, block_number DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_status_nonce ON transactions (status, nonce);










