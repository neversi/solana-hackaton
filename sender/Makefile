protoVT:
	rm -f pkg/pb/sender/*.go
	protoc --proto_path=api/sender --go_out=pkg/pb/sender --go_opt=paths=source_relative \
                --go-grpc_out=pkg/pb/sender --go-grpc_opt=paths=source_relative \
                --go-vtproto_out=pkg/pb/sender --go-vtproto_opt=paths=source_relative \
                --go-vtproto_opt=features=marshal+unmarshal+size \
                api/sender/*.proto