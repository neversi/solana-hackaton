include kafka.mk redis.mk nats.mk

ADDRESS = ""
SLOT = ""
lint:
	golangci-lint run -v

install-vt:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
	go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@latest

install-dotenv:
	go install github.com/joho/godotenv/cmd/godotenv@latest

solana-slot-confirmed:
	go build -o ./bin/solanaslot ./sender/cmd/solanaslot/main.go	
	godotenv -f envs/solanaslot-confirmed.env ./bin/solanaslot

solana-block-confirmed:
	go build -o ./bin/solanablock ./sender/cmd/solanablock/main.go	
	godotenv -f envs/solanablock-confirmed.env ./bin/solanablock

solana-block-finalized:
	go build -o ./bin/solanablock ./sender/cmd/solanablock/main.go	
	godotenv -f envs/solanablock-finalized.env ./bin/solanablock


push-slot:
	go build -o ./bin/slotpusher ./sender/cmd/slotpusher/main.go
	godotenv -f envs/solanaslot.env ./bin/slotpusher -slot $(SLOT)

solana-fetcher:
	go build -o ./bin/solanafetcher ./sender/cmd/solanafetcher/main.go
	godotenv -f envs/solanafetcher.env ./bin/solanafetcher

solana-filter-coin:
	go build -o ./bin/solanafilter ./solanafilter/cmd/solanafilter/main.go
	godotenv -f envs/solanafilter-coin.env ./bin/solanafilter

filter-push:
	go build -o ./bin/filterpusher ./solanafilter/cmd/filterpusher/main.go
	godotenv -f .env ./bin/filterpusher -address $(ADDRESS)

solana-listener:
	go build -o ./bin/solanalistener ./solanafilter/cmd/solanalistener/main.go
	godotenv -f envs/solanalistener.env ./bin/solanalistener

contract-storage:
	go build -o ./bin/contractstorage ./contractstorage/cmd/contractstorage/main.go
	CONFIG_PATH=./contractstorage/config/local.yml  ./bin/contractstorage

# Wallets Tester Service
wallets-tester-build:
	cd wallets_tester && make build

wallets-tester-run:
	cd wallets_tester && make run

wallets-tester-test:
	cd wallets_tester && make test

wallets-tester-grpc-only:
	cd wallets_tester && make run-grpc-only

wallets-tester-kafka-only:
	cd wallets_tester && make run-kafka-only

wallets-tester-docker:
	cd wallets_tester && make docker-build && make docker-run
