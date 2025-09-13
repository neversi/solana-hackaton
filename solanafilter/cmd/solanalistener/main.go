package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/neversi/solana-hackaton/solanafilter/internal/adapters/databus"
	"github.com/neversi/solana-hackaton/solanafilter/internal/config"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	scratchconfig "gitlab.owlidar.com/owl/scratch/pkg/config"
	scratchlogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

func main() {
	ctx := context.Background()

	cfg := &config.SolanaTxFilter{}
	if err := scratchconfig.Load(cfg); err != nil {
		log.Fatalf("config load error: %v", err)
	}

	logger := scratchlogger.InitLogger(ctx, cfg.LogLevel)

	var topic string

	switch cfg.FilterType {
	case config.TransferFilter:
		topic = cfg.Kafka.SolanaTransferTopic
	case config.SwapFilter:
		topic = cfg.Kafka.SolanaDEXTopic
	case config.CoinFilter:
		topic = cfg.Kafka.SolanaTokenTopic
	}

	db, err := databus.NewClient(logger, &cfg.Kafka, topic)
	if err != nil {
		log.Fatalf("fatal create databus: %v", err)
	}
	defer db.Close()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	done := make(chan struct{})

	cctx, cancel := context.WithCancel(ctx)
	go func() {
		sig := <-signalChan
		fmt.Println("\nReceived signal:", sig)

		cancel()
	}()

	switch cfg.FilterType {
	case config.TransferFilter:
		go func() {
			if err := db.ConsumeSolanaFilteredTransfer(
				cctx,
				func(ctx context.Context, txs []*model.Tx) error { return nil },
			); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatalf("error consuming txs: %v", err)
			}
			done <- struct{}{}
		}()
	case config.SwapFilter:
		go func() {
			if err := db.ConsumeSolanaFilteredSwaps(
				cctx,
				func(ctx context.Context, txs []*model.Tx) error { return nil },
			); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatalf("error consuming txs: %v", err)
			}
			done <- struct{}{}
		}()
	case config.CoinFilter:
		go func() {
			if err := db.ConsumeSolanaFilteredTokenTransfer(
				cctx,
				func(ctx context.Context, txs []*model.Tx) error { return nil },
			); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatalf("error consuming txs: %v", err)
			}
			done <- struct{}{}
		}()
	}

	<-done
}
