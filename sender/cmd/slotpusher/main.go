package main

import (
	"context"
	"flag"
	"log"

	"github.com/neversi/solana-hackaton/sender/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/sender/internal/config"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

var slot *uint64

func init() {
	slot = flag.Uint64("slot", 0, "test slot to push to kafka")
}

func main() {
	flag.Parse()
	ctx := context.Background()

	cfg := &config.SolanaFetcher{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	db, err := databus.NewClient(logger, &cfg.Kafka, "")
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}

	defer db.Close()

	if err := db.ProduceSlot(ctx, *slot, "-confirmed"); err != nil {
		log.Fatalf("could not produce to kafka: %w", err)
	}

	logger.Info(ctx, "Pushed slot", "slot", *slot)
}
