-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS wallets(
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() NOT NULL,
    public_key TEXT,
    private_key TEXT,
    chain TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS wallets_public_key_chain ON wallets(public_key, chain);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE wallets;
-- +goose StatementEnd
