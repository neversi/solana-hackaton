-- +goose Up
-- +goose StatementBegin
CREATE TABLE trader_poller (
    target_account  VARCHAR(255) NOT NULL PRIMARY KEY,
    last_signature VARCHAR(255) NOT NULL,
    last_slot BIGINT NOT NULL,
    last_polled_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE trader_poller;
-- +goose StatementEnd
