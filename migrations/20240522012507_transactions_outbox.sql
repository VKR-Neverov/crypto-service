-- +goose Up
-- +goose StatementBegin
CREATE TABLE transactions_outbox (
    id SERIAL PRIMARY KEY,
    message TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE transactions_outbox;
-- +goose StatementEnd
