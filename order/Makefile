proto:
	@echo "Generating protobuf files for order..."
	@mkdir -p pkg/docs
	protoc --proto_path=../common/proto/googleapis \
	       --proto_path=../common/proto/grpc-gateway \
	       --proto_path=api/ \
	       --go_out=pkg/pb/ --go_opt=paths=source_relative \
	       --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
	       --grpc-gateway_out=pkg/pb/ --grpc-gateway_opt=paths=source_relative \
	       --openapiv2_out=pkg/docs/ --openapiv2_opt=logtostderr=true,allow_merge=true,merge_file_name=api \
	       api/order/*.proto

DB_URL=postgres://user:admin@localhost:5432/orders

migrate-status:
	goose -dir db/migrations/postgres postgres $(DB_URL) status

migrate-up:
	goose -dir db/migrations/postgres postgres $(DB_URL) up
