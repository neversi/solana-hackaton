proto-taskmanager:
	@echo "Generating protobuf files..."
	rm -f pkg/pb/taskmanager/*.go
	protoc --proto_path=api/ --go_out=pkg/pb/ --go_opt=paths=source_relative \
        --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
        api/taskmanager/*.proto

proto-tmcron:
	@echo "Generating protobuf files..."
	rm -f pkg/pb/tmcron/*.go
	protoc --proto_path=api/ --go_out=pkg/pb/ --go_opt=paths=source_relative \
        --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
        api/tmcron/*.proto

DB_URL=postgres://user:admin@localhost:5432/taskmanager

init-migration:
	goose -dir db/migrations/postgres create init_migration sql

migrate-status:
	goose -dir db/migrations/postgres postgres $(DB_URL) status

migrate-up:
	goose -dir db/migrations/postgres postgres $(DB_URL) up

migrate-down:
	goose -dir db/migrations/postgres postgres $(DB_URL) down