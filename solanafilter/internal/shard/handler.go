package shard

import (
	"context"
	"log/slog"
	"slices"
	"sync"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	fmodel "github.com/neversi/solana-hackaton/userfilter/pkg/models"
	pb "github.com/neversi/solana-hackaton/userfilter/pkg/pb/dump"
	"github.com/neversi/solana-hackaton/userfilter/pkg/types"
	"google.golang.org/genproto/googleapis/type/money"
)

type PriceConverter interface {
	GetUSDAmount(ctx context.Context, address, amount string, timestamp uint64) (*money.Money, error)
}

type FilterHandler struct {
	logger *slog.Logger
	sm     sync.RWMutex

	filterByAddress      map[string]types.FilterID
	filterTypeByFilterID map[types.FilterID]types.FilterType
	usersByFilter        map[types.FilterID][]types.UserID
	rulesByFilter        map[types.FilterID]map[types.UserID]model.Rule

	filtersByUserID      map[types.UserID][]types.FilterID
	userIdByAddress      map[string]types.UserID
	filterNameByFilterID map[types.FilterID]string
	priceConverter       PriceConverter
}

func NewFilterHandler(
	name string,
	logger *slog.Logger,
	priceConverter PriceConverter,
) *FilterHandler {
	return &FilterHandler{
		logger:               logger.With("FilterHandler", name),
		filterByAddress:      map[string]types.FilterID{},
		filterTypeByFilterID: map[types.FilterID]types.FilterType{},
		usersByFilter:        map[types.FilterID][]types.UserID{},
		rulesByFilter:        make(map[types.FilterID]map[types.UserID]model.Rule),

		priceConverter: priceConverter,
	}
}

func (h *FilterHandler) GetUSDAmount(ctx context.Context, address, amount string, timestamp uint64) (*money.Money, error) {
	return h.priceConverter.GetUSDAmount(ctx, address, amount, timestamp)
}

func (h *FilterHandler) HandleFilter(filter fmodel.FilterPresent) error {
	h.logger.Info("new filter", "filter", filter)
	if filter.BlockchainSymbol != string(blockchain.SolanaSymbol) {
		return nil
	}
	h.sm.Lock()
	defer h.sm.Unlock()

	h.filterByAddress[filter.Address] = filter.ID
	h.filterTypeByFilterID[filter.ID] = filter.FilterType
	h.filterNameByFilterID[filter.ID] = filter.FilterName
	users := h.usersByFilter[filter.ID]

	users = append(users, types.UserID(filter.UserID))
	h.usersByFilter[filter.ID] = users

	return nil
}

func (h *FilterHandler) GetFilterNameByFilterID(filter types.FilterID) string {
	h.sm.RLock()
	defer h.sm.RUnlock()

	return h.filterNameByFilterID[filter]
}

func (h *FilterHandler) DeleteFilter(filter fmodel.FilterPresent) error {
	h.logger.Info("delete filter", "filter", filter)

	if filter.BlockchainSymbol != string(blockchain.SolanaSymbol) {
		return nil
	}

	h.sm.Lock()
	defer h.sm.Unlock()

	filterID, ok := h.filterByAddress[filter.Address]
	if ok {
		users, ok := h.usersByFilter[filter.ID]
		if !ok {
			delete(h.filterByAddress, filter.Address)
			delete(h.filterTypeByFilterID, filter.ID)
			return nil
		}
		users = slices.DeleteFunc(users, func(userId types.UserID) bool {
			return userId == types.UserID(filter.UserID)
		})

		if len(users) == 0 {
			delete(h.filterByAddress, filter.Address)
			delete(h.usersByFilter, filter.ID)
			delete(h.filterTypeByFilterID, filter.ID)
		} else {
			h.usersByFilter[filterID] = users
		}
	}

	return nil
}

func (h *FilterHandler) BatchDeleteFilter(filters []fmodel.FilterPresent) error {
	h.logger.Info("batch delete filters", "total", len(filters))

	for _, v := range filters {
		h.DeleteFilter(v)
	}

	return nil
}

func (h *FilterHandler) LoadFilter(rsp *pb.SolanaDumpResponse) error {
	h.sm.Lock()
	defer h.sm.Unlock()

	h.filterByAddress[rsp.Address] = types.FilterID(rsp.ID)
	h.filterTypeByFilterID[types.FilterID(rsp.ID)] = types.FilterType(rsp.FilterType)

	users := h.usersByFilter[types.FilterID(rsp.ID)]

	users = append(users, types.UserID(rsp.UserID))
	h.usersByFilter[types.FilterID(rsp.ID)] = users

	return nil
}

func (h *FilterHandler) HandleFilterRule(filter model.RuleRequest) error {
	h.logger.Info("new filter rule", "filter", filter)
	if filter.BlockchainSymbol != string(blockchain.SolanaSymbol) {
		return nil
	}
	h.sm.Lock()
	defer h.sm.Unlock()

	h.filterByAddress[filter.Address] = filter.FilterID
	h.filterTypeByFilterID[filter.FilterID] = filter.FilterType

	if h.rulesByFilter[filter.FilterID] == nil {
		h.rulesByFilter[filter.FilterID] = make(map[types.UserID]model.Rule)
	}
	h.rulesByFilter[filter.FilterID][filter.UserID] = model.Rule{
		MinAmount: filter.MinAmount,
		MaxAmount: filter.MaxAmount,
	}

	return nil
}

func (h *FilterHandler) LoadFilterRule(filter *pb.RuleDumpResponse, filterType string) error {
	h.logger.Info("load filter rule", "filter", filter)
	h.sm.Lock()
	defer h.sm.Unlock()

	h.filterByAddress[filter.Address] = types.FilterID(filter.FilterId)
	h.filterTypeByFilterID[types.FilterID(filter.FilterId)] = types.FilterType(filterType)
	if h.rulesByFilter[types.FilterID(filter.FilterId)] == nil {
		h.rulesByFilter[types.FilterID(filter.FilterId)] = make(map[types.UserID]model.Rule)
	}
	h.rulesByFilter[types.FilterID(filter.FilterId)][types.UserID(filter.UserId)] = model.Rule{
		MinAmount: filter.Rule.MinAmount,
		MaxAmount: filter.Rule.MaxAmount,
	}

	return nil
}

func (h *FilterHandler) GetUsersByFilterAndRule(acc string, amountUSD *money.Money) (types.FilterID, []types.UserID) {
	if filterID, ok := h.filterByAddress[acc]; ok {
		if users, ok := h.usersByFilter[filterID]; ok {
			ruleUsers := make([]types.UserID, 0, len(users))
			for _, user := range users {
				rule := h.rulesByFilter[filterID][user]
				if rule.MinAmount == nil {
					return filterID, ruleUsers
				}

				withinMax := rule.MaxAmount.Units > rule.MinAmount.Units &&
					amountUSD.Units <= rule.MaxAmount.Units
				_ = withinMax
				withinMin := rule.MinAmount.Units > 0 &&
					amountUSD.Units >= rule.MinAmount.Units

				// TODO add withinMax after top limit added
				if withinMin {
					ruleUsers = append(users, user)
				}
			}

			return filterID, ruleUsers
		}
	}
	return 0, nil
}

func (h *FilterHandler) GetFilterByAddress(addr string) (types.FilterID, bool) {
	h.sm.RLock()
	defer h.sm.RUnlock()

	val, ok := h.filterByAddress[addr]
	return val, ok
}

func (h *FilterHandler) GetFilterTypeByFilterID(filter types.FilterID) types.FilterType {
	h.sm.RLock()
	defer h.sm.RUnlock()

	return h.filterTypeByFilterID[filter]
}

func (h *FilterHandler) GetUsersByFilterID(filter types.FilterID) ([]types.UserID, bool) {
	h.sm.RLock()
	defer h.sm.RUnlock()

	val, ok := h.usersByFilter[filter]
	return val, ok
}
