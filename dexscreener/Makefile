proto-dexscreener:
	rm -f pkg/pb/dex/*.go
	protoc --proto_path=api/ --go_out=pkg/pb/ --go_opt=paths=source_relative \
        --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
        api/dex/*.proto