-- +goose Up
-- +goose StatementBegin

CREATE TYPE task_source AS ENUM ('SOURCE_GMGN', 'SOURCE_DEX_SCREENER');

CREATE TABLE cron_tasks (
	id BIGSERIAL PRIMARY KEY,

	task_payload   JSONB NOT NULL,
	service        VARCHAR(50) NOT NULL,
	priority       priority NOT NULL DEFAULT 'MEDIUM',
	interval       INTERVAL NOT NULL,
    source         task_source NOT NULL,
	created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS cron_tasks;

-- +goose StatementEnd
