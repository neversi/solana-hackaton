-- +goose Up
-- +goose StatementBegin


CREATE TABLE trader_account (
    account VARCHAR(255) PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TYPE order_status AS ENUM ('PENDING', 'OPENED', 'CLOSED', 'FAILED');

CREATE TABLE orders (
    id              SERIAL PRIMARY KEY,
    trader_account  VARCHAR(255) NOT NULL REFERENCES trader_account(account) ON DELETE CASCADE,
    token_address   VARCHAR(255) NOT NULL,
    buy_amount      INT NOT NULL,
    buy_amount_in_usd NUMERIC(36, 18) NOT NULL,
    sell_amount INT NOT NULL,
    sell_amount_in_usd NUMERIC(36, 18) NOT NULL,
    status          order_status NOT NULL DEFAULT 'PENDING',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX trader_account_token_status_opened_uidx 
ON orders(trader_account, token_address) 
WHERE status = 'OPENED' OR status = 'PENDING';

CREATE INDEX trader_account_status_idx ON orders(trader_account, status);


CREATE TYPE action_status AS ENUM ('PENDING', 'EXECUTED', 'FAILED');

CREATE TABLE order_action (
    id SERIAL PRIMARY KEY,
    status action_status NOT NULL DEFAULT 'PENDING',
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    action VARCHAR(10) NOT NULL CHECK (action IN ('BUY', 'SELL')),
    amount INT NOT NULL,
    price_in_usd NUMERIC(36, 18) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE INDEX order_id_idx ON order_action(order_id, status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_action;
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;
-- +goose StatementEnd
