proto-metrics_collector:
	mkdir -p pkg/pb/metrics_collector/
	rm -f pkg/pb/metrics_collector/*.go
	protoc -I=api \
	       --go_out=pkg/pb/ --go_opt=paths=source_relative \
	       --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
	       api/metrics_collector/*.proto


.PHONY: proto-metrics_collector


