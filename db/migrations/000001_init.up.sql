CREATE TABLE IF NOT EXISTS indexer_state (
    chain_id BIGINT NOT NULL,
    contract_address BYTEA NOT NULL,
    last_processed_block BIGINT NOT NULL DEFAULT 0,
    last_block_hash BYTEA,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, contract_address)
);

CREATE TABLE IF NOT EXISTS indexed_blocks (
    chain_id BIGINT NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash BYTEA NOT NULL,
    parent_hash BYTEA NOT NULL,
    timestamp BIGINT NOT NULL,
    canonical BOOLEAN NOT NULL DEFAULT TRUE,
    indexed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (chain_id, block_number)
);

CREATE INDEX IF NOT EXISTS idx_indexed_blocks_hash ON indexed_blocks (block_hash);

CREATE INDEX IF NOT EXISTS idx_indexed_blocks_canonical ON indexed_blocks (canonical);

CREATE TABLE IF NOT EXISTS decoded_events (
    chain_id BIGINT NOT NULL,
    contract_address BYTEA NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash BYTEA NOT NULL,
    tx_hash BYTEA NOT NULL,
    tx_index INT NOT NULL,
    log_index INT NOT NULL,
    topic0 BYTEA NOT NULL,
    event_name TEXT NOT NULL,
    event_signature TEXT NOT NULL,
    args JSONB NOT NULL,
    indexed_args JSONB NOT NULL,
    canonical BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (chain_id, tx_hash, log_index)
);

CREATE INDEX IF NOT EXISTS idx_decoded_events_contract_block
  ON decoded_events (contract_address, block_number);

CREATE INDEX IF NOT EXISTS idx_decoded_events_canonical
  ON decoded_events (canonical);

CREATE INDEX IF NOT EXISTS idx_decoded_events_topic0
  ON decoded_events (topic0);

CREATE INDEX IF NOT EXISTS idx_decoded_events_tx
  ON decoded_events (tx_hash);