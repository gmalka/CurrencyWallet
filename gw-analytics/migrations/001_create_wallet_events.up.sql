CREATE TABLE IF NOT EXISTS wallet_events (
    transaction_id String,
    user_id String,
    type LowCardinality(String),
    status LowCardinality(String),
    amount Float64,
    currency LowCardinality(String),
    to_amount Float64,
    to_currency LowCardinality(String),
    created_at DateTime64(6, 'UTC'),
    received_at DateTime64(6, 'UTC'),
    retry_count UInt32
)
ENGINE = ReplacingMergeTree()
ORDER BY transaction_id;
