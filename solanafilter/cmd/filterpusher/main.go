package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/telegrambot/pkg/pb/userfilter"
	"github.com/neversi/solana-hackaton/userfilter/pkg/models"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	scratchNats "gitlab.owlidar.com/owl/scratch/pkg/nats"
	"google.golang.org/protobuf/proto"
)

var address *string

func init() {
	address = flag.String("address", "", "test slot to push to kafka")
}

func main() {
	flag.Parse()
	ctx := context.Background()

	cfg := &config.SolanaTxFilter{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	scratchConfig := scratchNats.Config{
		ConnectionString: connectionString(&cfg.Nats),
	}

	client, err := scratchNats.New(scratchConfig, logger)
	if err != nil {
		panic(fmt.Sprintf("client nats: %v", err))
	}

	pbProduct := filterToPbFilter(&models.FilterPresent{
		ID:               types.FilterID(rand.Int64()),
		BlockchainSymbol: string(blockchain.SolanaSymbol),
		Address:          *address,
	})

	data, err := proto.Marshal(pbProduct)
	if err != nil {
		panic(err)
	}

	if err := client.Publish(ctx, cfg.Nats.FilterCreateSubject, data); err != nil {
		panic(err)
	}
}

func filterToPbFilter(filter *models.FilterPresent) *userfilter.Filter {
	return &userfilter.Filter{
		FilterId:         int64(filter.ID),
		BlockchainSymbol: filter.BlockchainSymbol,
		Address:          filter.Address,
	}
}

func connectionString(cfg *config.Nats) string {
	const baseURL = "nats://"
	const colonSep = ":"
	const sep = "@"

	var builder strings.Builder

	if cfg.User == "" && cfg.Password == "" {
		builder.Grow(len(baseURL) + len(cfg.Host))
		builder.WriteString(baseURL)
		builder.WriteString(cfg.Host)

		return builder.String()
	}

	builder.Grow(len(baseURL) +
		len(cfg.User) +
		len(colonSep) +
		len(cfg.Password) +
		len(sep) +
		len(cfg.Host))

	builder.WriteString(baseURL)
	builder.WriteString(cfg.User)
	builder.WriteString(colonSep)
	builder.WriteString(cfg.Password)
	builder.WriteString(sep)
	builder.WriteString(cfg.Host)

	return builder.String()
}
