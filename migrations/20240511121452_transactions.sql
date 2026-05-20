-- +goose Up
-- +goose StatementBegin
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() NOT NULL,
    from_address TEXT,
    to_address TEXT,
    amount BIGINT,
    chain TEXT,
    token TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    hash TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
