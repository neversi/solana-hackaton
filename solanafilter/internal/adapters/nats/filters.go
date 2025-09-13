package nats

import (
	"context"
	"fmt"

	gnats "github.com/nats-io/nats.go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	"github.com/neversi/solana-hackaton/userfilter/pkg/models"
	"github.com/neversi/solana-hackaton/userfilter/pkg/pb/userfilter"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/protobuf/proto"
)

// ConsumeFilters subscribes to NATS subject for single filter updates
// and processes them using the provided onChangeFilter callback.
func (c *Client) ConsumeFilters(
	ctx context.Context,
	subject string,
	onChangeFilter func(models.FilterPresent) error,
) error {
	sub, err := c.cli.Subscribe(ctx, subject, func(msg *gnats.Msg) {
		filter := userfilter.CreatedFilter{}
		if err := proto.Unmarshal(msg.Data, &filter); err != nil {
			c.logger.Error(ctx, "unmarshal filter error", "err", err)
			return
		}

		if err := onChangeFilter(models.FilterPresent{
			ID:               types.FilterID(filter.GetFilterId()),
			BlockchainSymbol: filter.GetBlockchainSymbol(),
			Address:          filter.GetAddress(),
			FilterType:       pbTypeToType(filter.GetFilterType()),
			UserID:           filter.GetUserId(),
		}); err != nil {
			c.logger.Error(ctx, "onNewFilter error", "err", err)
			return
		}
	})

	if err != nil {
		return fmt.Errorf("could not subscribe to filters: %w", err)
	}

	<-ctx.Done()
	c.logger.Info(ctx, "unsubscribing from filters")
	if err := sub.Unsubscribe(); err != nil {
		c.logger.Error(ctx, "unsubscribe error", "err", err)
	}
	return nil
}

// ConsumeBatchDeleteFilters subscribes to NATS subject for batch filter deletion events.
// Processes multiple filters at once using the provided onChangeFilter callback.
func (c *Client) ConsumeBatchDeleteFilters(
	ctx context.Context,
	subject string,
	onChangeFilter func([]models.FilterPresent) error,
) error {
	sub, err := c.cli.Subscribe(ctx, subject, func(msg *gnats.Msg) {
		filtersToDelete := new(userfilter.DeletedFilters)
		if err := proto.Unmarshal(msg.Data, filtersToDelete); err != nil {
			c.logger.Error(ctx, "unmarshal filter error", "err", err)
			return
		}

		if err := onChangeFilter(pbDeletedFiltersToInternal(filtersToDelete)); err != nil {
			c.logger.Error(ctx, "onNewFilter error", "err", err)
			return
		}
	})

	if err != nil {
		return fmt.Errorf("could not subscribe to filters: %w", err)
	}

	<-ctx.Done()
	c.logger.Info(ctx, "unsubscribing from filters")
	if err := sub.Unsubscribe(); err != nil {
		c.logger.Error(ctx, "unsubscribe error", "err", err)
	}
	return nil
}

// ConsumeFilterRules subscribes to NATS subject for filter rule changes.
func (c *Client) ConsumeFilterRules(
	ctx context.Context,
	subject string,
	onFilterRuleChange func(model.RuleRequest) error,
) error {
	sub, err := c.cli.Subscribe(ctx, subject, func(msg *gnats.Msg) {
		filterPb := new(userfilter.ShardRule)

		if err := proto.Unmarshal(msg.Data, filterPb); err != nil {
			c.logger.Error(ctx, "filter rule unmarshalling", "err", err)
			return
		}

		ruleRequest := model.RuleRequest{
			FilterID:         types.FilterID(filterPb.FilterId),
			UserID:           types.UserID(filterPb.UserId),
			BlockchainSymbol: filterPb.GetBlockchainSymbol(),
			Address:          filterPb.GetAddress(),
			FilterType:       pbTypeToType(filterPb.GetFilterType()),
			MinAmount:        filterPb.Rule.MinAmount,
			MaxAmount:        filterPb.Rule.MaxAmount,
		}
		if err := onFilterRuleChange(ruleRequest); err != nil {
			c.logger.Error(ctx, "onNewFilter error", "err", err)
			return
		}
	})

	if err != nil {
		return fmt.Errorf("could not subscribe to filter rules: %w", err)
	}

	<-ctx.Done()
	c.logger.Info(ctx, "unsubscribing from filters")
	if err := sub.Unsubscribe(); err != nil {
		c.logger.Error(ctx, "unsubscribe error", "err", err)
	}
	return nil
}

func pbTypeToType(pbT userfilter.FilterType) types.FilterType {
	switch pbT.String() {
	case "Wallet":
		return types.WalletFilter
	case "DEX":
		return types.DexFilter
	case "Coin":
		return types.CoinFilter
	default:
		return ""
	}
}

func pbDeletedFiltersToInternal(req *userfilter.DeletedFilters) []models.FilterPresent {
	filters := make([]models.FilterPresent, 0, len(req.GetFilters()))

	for _, pbFilter := range req.GetFilters() {
		filters = append(filters, models.FilterPresent{
			ID:               types.FilterID(pbFilter.GetFilterId()),
			BlockchainSymbol: pbFilter.GetBlockchainSymbol(),
			Address:          pbFilter.GetAddress(),
			FilterType:       pbTypeToType(pbFilter.GetFilterType()),
			UserID:           pbFilter.GetUserId(),
		})
	}

	return filters
}
