-- +goose Up
-- +goose StatementBegin

CREATE TYPE task_status AS ENUM ('FAILED', 'IN_PROGRESS', 'COMPLETED');
CREATE TYPE priority AS ENUM ('HIGH', 'MEDIUM', 'LOW');

CREATE TABLE tasks (
	id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	task_payload    JSONB NOT NULL,
	status          task_status NOT NULL DEFAULT 'IN_PROGRESS',
	service         VARCHAR(50) NOT NULL,
	priority        priority NOT NULL DEFAULT 'MEDIUM',
	failure_reason  TEXT NOT NULL DEFAULT '',
	updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_status ON tasks (status);
CREATE INDEX idx_tasks_service ON tasks (service);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_tasks_status;
DROP INDEX IF EXISTS idx_tasks_service;

DROP TABLE IF EXISTS tasks;

DROP TYPE IF EXISTS task_status;
DROP TYPE IF EXISTS priority;

-- +goose StatementEnd
