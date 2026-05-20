-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS clients_wallets(
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() NOT NULL,
    client_id UUID,
    wallet_id UUID REFERENCES wallets(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE clients_wallets;
-- +goose StatementEnd
