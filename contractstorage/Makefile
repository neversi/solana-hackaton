proto-contractstorage:
	@echo "Generating protobuf files..."
	@mkdir -p pkg/docs
	protoc --proto_path=../common/proto/googleapis --proto_path=../common/proto/grpc-gateway --proto_path=api/ \
		--go_out=pkg/pb/ --go_opt=paths=source_relative \
		--go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=pkg/pb/ --grpc-gateway_opt=paths=source_relative \
		--openapiv2_out=pkg/docs/ --openapiv2_opt=logtostderr=true,allow_merge=true,merge_file_name=api \
		api/contractstorage/*.proto