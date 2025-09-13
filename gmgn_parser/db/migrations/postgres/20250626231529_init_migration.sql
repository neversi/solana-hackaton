-- +goose Up
-- +goose StatementBegin
CREATE TABLE proxy (
    id                         SERIAL    primary key,
    addr                       VARCHAR   not null,
    consumer                   VARCHAR   not null,
    max_connections_per_host   INTEGER   not null,
    default_ban_duration       BIGINT    not null,
    provider                   VARCHAR   not null
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS proxy;
-- +goose StatementEnd
