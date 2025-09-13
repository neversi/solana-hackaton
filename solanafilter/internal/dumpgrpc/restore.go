package dumpgrpc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"time"

	pb "github.com/neversi/solana-hackaton/userfilter/pkg/pb/dump"
)

// UnavalibleShardType ...
var UnavalibleShardType = errors.New("unavalible shard type")

// RestoreOptions ...
type RestoreOptions struct {
	Attempts      int
	RetryInterval time.Duration
}

// RestoreFromDump ...
func (c *Client) RestoreFromDump(ctx context.Context, opts RestoreOptions) error {
	const fn = "RestoreFromDump"
	t := time.Now()
	var err error

	c.logger.Info(ctx, buildDumpMetaRequestInfo(c.conn.Target()))

	for i := 0; i < opts.Attempts; i++ {
		c.logger.Info(ctx, "Attempting to restore from dump. Attempts left: ", opts.Attempts-i)

		err = c.restore(ctx, opts)
		if err != nil {
			time.Sleep(opts.RetryInterval)
			continue
		}

		break
	}

	if err == nil && opts.Attempts > 0 {
		c.logger.Info(ctx, "Total restore time: ", "duration", time.Since(t).String())
	}

	return err
}

func (c *Client) RestoreRulesFromDump(ctx context.Context, opts RestoreOptions) error {
	const fn = "RestoreRulesFromDump"
	t := time.Now()
	var err error

	c.logger.Info(ctx, buildDumpMetaRequestInfo(c.conn.Target()))

	for i := 0; i < opts.Attempts; i++ {
		c.logger.Info(ctx, "Attempting to restore rules from dump. Attempts left: ", opts.Attempts-i)

		err = c.restoreFilterRule(ctx, opts)
		if err != nil {
			time.Sleep(opts.RetryInterval)
			continue
		}

		break
	}

	if err == nil && opts.Attempts > 0 {
		c.logger.Info(ctx, "Total restore time: ", "duration", time.Since(t).String())
	}

	return err
}

func (c *Client) restore(ctx context.Context, opts RestoreOptions) (err error) {
	const fn = "restore"

	defer func() {
		if r := recover(); r != nil {
			c.logger.Info(ctx, "[panic]: Panic in dump: %s", r, string(debug.Stack()))
			if err == nil {
				err = fmt.Errorf("%s", r)
			}
		}
		if err != nil {
			c.logger.Info(ctx, "Dump apply error: ", err)
		}
	}()

	filterTypes := []pb.FilterType{pb.FilterType_Wallet, pb.FilterType_Coin, pb.FilterType_DEX}

	for _, filterType := range filterTypes {
		var stream pb.Dump_DumpSolanaClient
		stream, err = c.dumpClient.DumpSolana(ctx, &pb.SolanaDumpRequest{
			FilterType: filterType,
		})
		if err != nil {
			return fmt.Errorf("[%s] %w", fn, err)
		}

		var response *pb.SolanaDumpResponse
		i := 0
		for {
			response, err = stream.Recv()
			if err == io.EOF {
				c.logger.Info(ctx, "Reached EOF from gRPC stream, dump restored")
				err = nil
				break
			}

			if err != nil {
				return fmt.Errorf("[%s] %w", fn, err)
			}

			c.logger.Info(ctx, "debug filter", "i", i, "filter", *response)

			err = c.dumpLoader.LoadFilter(response)
			if err != nil {
				c.logger.Info(ctx, "Error loading products", err)
			}

			i++
			if i%1 == 0 {
				c.logger.Info(ctx, "Restored filter", "idx", i)
			}
		}
	}

	return
}

// restoreFilterRule ...
func (c *Client) restoreFilterRule(ctx context.Context, opts RestoreOptions) (err error) {
	const fn = "restoreFilterRule"

	defer func() {
		if r := recover(); r != nil {
			c.logger.Info(ctx, "[panic]: Panic in dump: %s", r, string(debug.Stack()))
			if err == nil {
				err = fmt.Errorf("%s", r)
			}
		}
		if err != nil {
			c.logger.Info(ctx, "Dump apply error: ", err)
		}
	}()

	filterTypes := []pb.FilterType{pb.FilterType_Wallet, pb.FilterType_Coin, pb.FilterType_DEX}

	for _, filterType := range filterTypes {
		var stream pb.Dump_DumpFilterRuleClient
		stream, err = c.dumpClient.DumpFilterRule(ctx, &pb.EthereumDumpRequest{
			// TODO fix
			FilterID: &pb.FilterID{
				From: 0,
				To:   100_000,
			},
			BlockchainSymbol: "SOL",
			FilterType:       filterType,
		})
		if err != nil {
			return fmt.Errorf("[%s] %w", fn, err)
		}

		var response *pb.RuleDumpResponse
		i := 0
		for {
			response, err = stream.Recv()
			if err == io.EOF {
				c.logger.Info(ctx, "Reached EOF from gRPC stream, dump restored")
				err = nil
				break
			}

			if err != nil {
				return fmt.Errorf("[%s] %w", fn, err)
			}

			c.logger.Info(ctx, "debug filter rule", "i", i, "filter", *response)

			err = c.dumpLoader.LoadFilterRule(response, filterType.String())
			if err != nil {
				c.logger.Info(ctx, "Error loading products", err)
			}

			i++
			if i%1 == 0 {
				c.logger.Info(ctx, "Restored rule", i)
			}
		}
	}

	return
}

// buildDumpMetaRequestInfo ...
func buildDumpMetaRequestInfo(gRPCTarget string) string {
	return fmt.Sprintf("Request dump metadata --> gRPC %s", gRPCTarget)
}
