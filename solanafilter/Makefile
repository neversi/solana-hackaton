protoVT:
	rm -f pkg/pb/solanafilter/*.go
	protoc --proto_path=api/ --proto_path=../common/proto/googleapis --go_out=pkg/pb --go_opt=paths=source_relative \
                --go-grpc_out=pkg/pb --go-grpc_opt=paths=source_relative \
                --go-vtproto_out=pkg/pb --go-vtproto_opt=paths=source_relative \
                --go-vtproto_opt=features=marshal+unmarshal+size \
                api/solanafilter/*.proto

proto-account-manager:
	rm -f pkg/pb/accountmanager/*.go
	protoc --proto_path=api/ --go_out=pkg/pb/ --go_opt=paths=source_relative \
        --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
        api/accountmanager/*.proto

proto-raydium:
	rm -f pkg/pb/pools/*.go
	protoc --proto_path=api/ --go_out=pkg/pb --go_opt=paths=source_relative \
                --go-grpc_out=pkg/pb --go-grpc_opt=paths=source_relative \
                --go-vtproto_out=pkg/pb --go-vtproto_opt=paths=source_relative \
                --go-vtproto_opt=features=marshal+unmarshal+size \
                api/pools/*.proto
