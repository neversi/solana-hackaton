proto-gmgn_parser:
	mkdir -p pkg/pb/gmgn_parser/
	rm -f pkg/pb/gmgn_parser/*.go
	protoc -I=api \
	       --go_out=pkg/pb/ --go_opt=paths=source_relative \
	       --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
	       api/gmgn_parser/*.proto


.PHONY: migration-up

migration-up:
	@cd db/migrations/postgres && goose postgres "user=user password=admin sslmode=disable host=127.0.0.1 port=5432 database=gmgn_parser" up
