-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS invoices_wallets(
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4() NOT NULL,
    invoice_id UUID,
    wallet_id UUID REFERENCES wallets(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE invoices_wallets;
-- +goose StatementEnd