proto:
	mkdir -p pkg/pb/poller/
	rm -f pkg/pb/poller/*.go
	protoc -I=api \
	       --go_out=pkg/pb/ --go_opt=paths=source_relative \
	       --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
	       api/*.proto
