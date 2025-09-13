-- +goose Up
-- +goose StatementBegin
CREATE TABLE last_active_timestamp (
    id           SERIAL PRIMARY KEY,
    holdings_lat INTEGER,
    activity_lat INTEGER,
    wallet_addr  VARCHAR(255) NOT NULL UNIQUE
);

CREATE INDEX idx_lat_wallet_addr ON last_active_timestamp(wallet_addr);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS LAT;
-- +goose StatementEnd
