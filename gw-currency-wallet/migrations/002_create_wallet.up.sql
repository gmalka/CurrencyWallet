CREATE TABLE IF NOT EXISTS wallet (
    user_id UUID NOT NULL REFERENCES users(id),
    currency TEXT NOT NULL,
    balance NUMERIC(19, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, currency)
);
