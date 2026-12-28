CREATE TABLE IF NOT EXISTS exchange_rates (
    currency TEXT PRIMARY KEY,
    rate NUMERIC(24, 12) NOT NULL CHECK (rate > 0)
);

INSERT INTO exchange_rates (currency, rate) VALUES
    ('USD', 1),
    ('RUB', 90),
    ('EUR', 0.85)
ON CONFLICT (currency) DO NOTHING;
