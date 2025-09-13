package redis

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/goccy/go-json"

	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	pb "github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	"github.com/redis/go-redis/v9"
)

const (
	ethKeyPrefix    = "eth:"
	tonKeyPrefix    = "ton:"
	solKeyPrefix    = "sol"
	solNamePrefix   = "sol:name:"       // Индекс по именам: sol:name:{name} -> set{addresses}
	solNameIndexKey = "sol:names:index" // Sorted set всех имен токенов
)

// SaveETHContracts сохраняет несколько Ethereum контрактов
func (s *Store) SaveETHContracts(ctx context.Context, contracts []models.ETHContract) error {
	const fn = "SaveETHContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(contracts) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
	now := time.Now()

	for i := range contracts {
		contracts[i].UpdatedAt = now
		if contracts[i].CreatedAt.IsZero() {
			contracts[i].CreatedAt = now
		}

		data, err := json.Marshal(contracts[i])
		if err != nil {
			return fmt.Errorf("failed to marshal contract: %w", err)
		}

		key := fmt.Sprintf("%s:%s:%s", contracts[i].Network, contracts[i].Type, contracts[i].Address)
		pipe.Set(ctx, key, data, 0)
		setKey := getSetKey(contracts[i].Network, contracts[i].Type)
		count := pipe.ZCount(ctx, setKey, "-inf", "+inf")
		pipe.ZAdd(ctx, setKey, redis.Z{
			Score:  float64(count.Val()),
			Member: key,
		})
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute pipeline: %w", err)
	}

	return nil
}

// GetETHContracts получает несколько Ethereum контрактов по адресам
func (s *Store) GetETHContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, error) {
	const fn = "GetETHContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(addresses) == 0 {
		return nil, nil
	}

	// Формируем ключи для MGET
	keys := make([]string, len(addresses))
	for i := range addresses {
		keys[i] = fmt.Sprintf("%s:%s:%s", addresses[i].Network, addresses[i].Type, addresses[i].Address)
	}

	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.ETHContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}

		strVal, ok := result.(string)
		if !ok {
			return nil, fmt.Errorf("invalid type for contract data at index %d", i)
		}

		var contract models.ETHContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			return nil, fmt.Errorf("failed to unmarshal contract at index %d: %w", i, err)
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}

// SaveTONContracts сохраняет несколько TON контрактов
func (s *Store) SaveTONContracts(ctx context.Context, contracts []models.TONContract) error {
	const fn = "SaveTONContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(contracts) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
	now := time.Now()

	for i := range contracts {
		contracts[i].UpdatedAt = now
		if contracts[i].CreatedAt.IsZero() {
			contracts[i].CreatedAt = now
		}

		data, err := json.Marshal(contracts[i])
		if err != nil {
			return fmt.Errorf("failed to marshal contract: %w", err)
		}

		key := tonKeyPrefix + contracts[i].Address
		pipe.Set(ctx, key, data, 0)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute pipeline: %w", err)
	}

	return nil
}

// GetTONContracts получает несколько TON контрактов по адресам
func (s *Store) GetTONContracts(ctx context.Context, addresses []string) ([]models.TONContract, error) {
	const fn = "GetTONContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(addresses) == 0 {
		return nil, nil
	}

	keys := make([]string, len(addresses))
	for i, addr := range addresses {
		keys[i] = tonKeyPrefix + addr
	}

	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.TONContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}

		strVal, ok := result.(string)
		if !ok {
			return nil, fmt.Errorf("invalid type for contract data at index %d", i)
		}

		var contract models.TONContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			return nil, fmt.Errorf("failed to unmarshal contract at index %d: %w", i, err)
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}

// SaveSOLContracts сохраняет несколько Solana контрактов
func (s *Store) SaveSOLContracts(ctx context.Context, contracts []models.SOLContract) error {
	const fn = "SaveSOLContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(contracts) == 0 {
		return nil
	}

	pipe := s.client.Pipeline()
	now := time.Now()

	for i := range contracts {
		contracts[i].UpdatedAt = now
		if contracts[i].CreatedAt.IsZero() {
			contracts[i].CreatedAt = now
		}

		data, err := json.Marshal(contracts[i])
		if err != nil {
			return fmt.Errorf("failed to marshal contract: %w", err)
		}

		key := fmt.Sprintf("%s:%s:%s", solKeyPrefix, contracts[i].Type, contracts[i].Address)
		pipe.Set(ctx, key, data, 0)
		setKey := getSetKey(solKeyPrefix, contracts[i].Type)
		count := pipe.ZCount(ctx, setKey, "-inf", "+inf")
		pipe.ZAdd(ctx, setKey, redis.Z{
			Score:  float64(count.Val()),
			Member: key,
		})

		// Создаем индекс по имени токена (только для типа Coin)
		log.Debug("Processing contract for name index",
			"address", contracts[i].Address,
			"name", contracts[i].Name,
			"type", contracts[i].Type,
			"expected_type", pb.FilterType_Coin.String(),
		)

		if contracts[i].Type == pb.FilterType_Coin.String() && contracts[i].Name != "" {
			// Нормализуем имя в lower-case
			lowerName := strings.ToLower(contracts[i].Name)

			// Старый индекс Set для обратной совместимости (lower-case)
			nameKeyLower := solNamePrefix + lowerName
			pipe.SAdd(ctx, nameKeyLower, contracts[i].Address)

			// Новый ZSET-индекс по имени (lower-case) для стабильной пагинации
			zKey := nameZKey(lowerName)
			pipe.ZAdd(ctx, zKey, redis.Z{
				Score:  float64(now.Unix()),
				Member: contracts[i].Address,
			})

			// Добавляем имя в общий индекс имен
			pipe.ZAdd(ctx, solNameIndexKey, redis.Z{
				Score:  float64(now.Unix()),
				Member: lowerName,
			})
		} else {
			log.Debug("Skipping name index creation",
				"type_match", contracts[i].Type == pb.FilterType_Coin.String(),
				"name_not_empty", contracts[i].Name != "",
			)
		}
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute pipeline: %w", err)
	}

	return nil
}

// GetSOLContracts получает несколько Solana контрактов по адресам
func (s *Store) GetSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, error) {
	const fn = "GetSOLContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if len(addresses) == 0 {
		return nil, nil
	}

	// Формируем ключи для MGET
	keys := make([]string, len(addresses))
	for i := range addresses {
		keys[i] = fmt.Sprintf("%s:%s:%s", solKeyPrefix, addresses[i].Type, addresses[i].Address)
	}

	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.SOLContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}

		strVal, ok := result.(string)
		if !ok {
			return nil, fmt.Errorf("invalid type for contract data at index %d", i)
		}

		var contract models.SOLContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			return nil, fmt.Errorf("failed to unmarshal contract at index %d: %w", i, err)
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func (s *Store) ListSOLContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error) {
	const fn = "ListSOLContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	setKey := getSetKey(solKeyPrefix, pb.FilterType_DEX.String())
	count := s.client.ZCount(ctx, setKey, "-inf", "+inf")
	if count.Err() != nil {
		if count.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
		return nil, count.Err()
	}

	keys := s.client.ZRange(ctx, setKey, 0, math.MaxInt64)
	if keys.Err() != nil {
		if keys.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
		return nil, keys.Err()
	}

	vals := s.client.MGet(ctx, keys.Val()...)
	if vals.Err() != nil {
		if vals.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
	}

	res := make([]models.DexInfo, 0, len(vals.Val()))
	for i, val := range vals.Val() {
		strVal, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("invalid type for contract at %d", i)
		}

		var contract models.SOLContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			return nil, fmt.Errorf("failed to unmarshal contract at index %d: %w", i, err)
		}

		res = append(res, models.DexInfo{
			Address: contract.Address,
			Text:    contract.Text,
			Name:    contract.Name,
		})
	}

	return &models.Dexes{
		Infos: res,
	}, nil
}

func (s *Store) ListETHContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error) {
	const fn = "ListETHContracts"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	setKey := getSetKey(req.Network, pb.FilterType_DEX.String())
	count := s.client.ZCount(ctx, setKey, "-inf", "+inf")
	if count.Err() != nil {
		if count.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
		return nil, count.Err()
	}

	keys := s.client.ZRange(ctx, setKey, 0, math.MaxInt64)
	if keys.Err() != nil {
		if keys.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
		return nil, keys.Err()
	}

	vals := s.client.MGet(ctx, keys.Val()...)
	if vals.Err() != nil {
		if vals.Err() == redis.Nil {
			return &models.Dexes{}, nil
		}
	}

	res := make([]models.DexInfo, 0, len(vals.Val()))
	for i, val := range vals.Val() {
		strVal, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("invalid type for contract data at index %d", i)
		}

		var contract models.ETHContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			return nil, fmt.Errorf("failed to unmarshal contract at index %d: %w", i, err)
		}

		res = append(res, models.DexInfo{
			Address: contract.Address,
			Text:    contract.Text,
			Name:    contract.Name,
		})
	}

	return &models.Dexes{
		Infos: res,
	}, nil
}

func (s *Store) GetAddressEthInfo(ctx context.Context, req models.TokenRequest) (*models.Token, error) {
	rsp, err := s.client.Get(ctx, ethCoinKey(req)).Result()
	if err != nil {
		return nil, err
	}
	res := new(models.Token)
	if err = json.Unmarshal([]byte(rsp), res); err != nil {
		return nil, err
	}

	return res, nil
}

func (s *Store) SaveEthTokenInfo(ctx context.Context, req models.TokenRequest, info *models.Token) error {
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, ethCoinKey(req), data, 0).Err()
}

func ethCoinKey(req models.TokenRequest) string {
	return fmt.Sprintf("coin:%s%s", req.Blockchain, req.Address)
}

func getSetKey(blockchain, accType string) string {
	return fmt.Sprintf("%s:%s:sorted_keys", blockchain, accType)
}

func nameZKey(lowerName string) string {
	return solNamePrefix + lowerName + ":z"
}

// GetSOLContractsByName получает Solana контракты по точному совпадению имени
func (s *Store) GetSOLContractsByName(ctx context.Context, name string, contractType string) ([]models.SOLContract, error) {
	const fn = "GetSOLContractsByName"
	log := s.logger.GetSlogLogger().With("fn", fn, "name", name)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}

	// Получаем адреса токенов с данным именем из индекса
	nameKey := solNamePrefix + name
	log.Debug("Looking for name index", "key", nameKey)

	addresses, err := s.client.SMembers(ctx, nameKey).Result()
	if err != nil {
		if err == redis.Nil {
			log.Debug("Name index not found", "key", nameKey)
			return []models.SOLContract{}, nil
		}
		return nil, fmt.Errorf("failed to get addresses by name: %w", err)
	}

	log.Debug("Found addresses in name index", "count", len(addresses), "addresses", addresses)

	if len(addresses) == 0 {
		log.Debug("No addresses found for name", "name", name)
		return []models.SOLContract{}, nil
	}

	// Формируем ключи для MGET
	keys := make([]string, len(addresses))
	for i, addr := range addresses {
		keys[i] = fmt.Sprintf("%s:%s:%s", solKeyPrefix, contractType, addr)
	}

	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.SOLContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}

		strVal, ok := result.(string)
		if !ok {
			log.Warn("invalid type for contract data", "index", i)
			continue
		}

		var contract models.SOLContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			log.Warn("failed to unmarshal contract", "index", i, "error", err)
			continue
		}

		contracts = append(contracts, contract)
	}

	log.Debug("found contracts by name", "count", len(contracts))
	return contracts, nil
}

// ListSOLContractsByNamePaginatedLower возвращает контракты по lower-case имени с пагинацией используя ZSET; при отсутствии ZSET выполняет lazy backfill из старых Set
func (s *Store) ListSOLContractsByNamePaginatedLower(ctx context.Context, lowerName string, contractType string, page, pageSize int32) ([]models.SOLContract, uint32, int32, error) {
	const fn = "ListSOLContractsByNamePaginatedLower"
	log := s.logger.GetSlogLogger().With("fn", fn, "name", lowerName)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	if lowerName == "" {
		return nil, 0, 0, fmt.Errorf("name cannot be empty")
	}

	zkey := nameZKey(lowerName)

	// Проверяем есть ли ZSET
	total := s.client.ZCard(ctx, zkey)
	if err := total.Err(); err != nil && err != redis.Nil {
		return nil, 0, 0, fmt.Errorf("failed to ZCARD: %w", err)
	}

	// Lazy backfill если ZSET пустой
	if total.Val() == 0 {
		var addresses []string

		// Пробуем lower-case Set
		nameKeyLower := solNamePrefix + lowerName
		members, err := s.client.SMembers(ctx, nameKeyLower).Result()
		if err != nil && err != redis.Nil {
			return nil, 0, 0, fmt.Errorf("failed to get lower set: %w", err)
		}
		addresses = append(addresses, members...)

		// Если пусто, сканируем старые Set c любым регистром
		if len(addresses) == 0 {
			var cursor uint64
			pattern := solNamePrefix + "*"
			for {
				keys, next, err := s.client.Scan(ctx, cursor, pattern, 100).Result()
				if err != nil {
					return nil, 0, 0, fmt.Errorf("scan error: %w", err)
				}
				for _, k := range keys {
					// пропускаем zset ключи
					if strings.HasSuffix(k, ":z") {
						continue
					}
					// извлекаем имя из ключа
					namePart := strings.TrimPrefix(k, solNamePrefix)
					if strings.ToLower(namePart) == lowerName {
						mems, err := s.client.SMembers(ctx, k).Result()
						if err == nil && len(mems) > 0 {
							addresses = append(addresses, mems...)
						}
					}
				}
				cursor = next
				if cursor == 0 {
					break
				}
			}
		}

		if len(addresses) > 0 {
			pipe := s.client.Pipeline()
			now := time.Now()
			for _, addr := range addresses {
				pipe.ZAdd(ctx, zkey, redis.Z{Score: float64(now.Unix()), Member: addr})
			}
			if _, err := pipe.Exec(ctx); err != nil {
				log.Warn("backfill ZSET failed", "error", err)
			}
			// пересчитать total
			total = s.client.ZCard(ctx, zkey)
		}
	}

	// Значения по умолчанию пагинации
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 100
	} else if pageSize > 1000 {
		pageSize = 1000
	}

	totalCount := uint32(total.Val())
	var totalPages int32
	if totalCount == 0 {
		totalPages = 0
	} else {
		totalPages = int32((int(totalCount) + int(pageSize) - 1) / int(pageSize))
	}

	// Избегаем переполнений при вычислении смещения
	start := int((int64(page) - 1) * int64(pageSize))
	stop := start + int(pageSize) - 1

	addrRange := s.client.ZRange(ctx, zkey, int64(start), int64(stop))
	if err := addrRange.Err(); err != nil && err != redis.Nil {
		return nil, 0, 0, fmt.Errorf("failed to ZRANGE: %w", err)
	}
	addresses := addrRange.Val()
	if len(addresses) == 0 {
		return []models.SOLContract{}, totalCount, totalPages, nil
	}

	// Формируем ключи для MGET
	keys := make([]string, len(addresses))
	for i, addr := range addresses {
		keys[i] = fmt.Sprintf("%s:%s:%s", solKeyPrefix, contractType, addr)
	}

	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.SOLContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}
		strVal, ok := result.(string)
		if !ok {
			log.Warn("invalid type for contract", "index", i)
			continue
		}
		var contract models.SOLContract
		if err := json.Unmarshal([]byte(strVal), &contract); err != nil {
			log.Warn("failed to unmarshal contract", "index", i, "error", err)
			continue
		}
		contracts = append(contracts, contract)
	}

	return contracts, totalCount, totalPages, nil
}

// ListSOLContractsPagination ...
func (s *Store) ListSOLContractsPagination(
	ctx context.Context,
	contractType string,
	page, pageSize int32,
) ([]models.SOLContract, uint32, int32, error) {
	const fn = "ListSOLContractsByNamePrefixPaginatedLower"
	log := s.logger.GetSlogLogger().With("fn", fn)

	startTime := time.Now()
	defer func() {
		executionTime := time.Since(startTime)
		if executionTime > s.lowExecutionTime {
			log.Warn("slow operation detected", "execution_time", executionTime)
		}
	}()

	// Собираем все адреса из индекса имён
	var cursor uint64
	addressSet := make(map[string]struct{}, 1024)
	for {
		scan := s.client.ZScan(ctx, solNameIndexKey, cursor, "*", 1000)
		keys, next, err := scan.Result()
		if err != nil {
			if err == redis.Nil {
				break
			}
			return nil, 0, 0, fmt.Errorf("failed to ZSCAN names index: %w", err)
		}
		// keys — плоский срез: member, score, member, score ...
		for i := 0; i < len(keys); i += 2 {
			name := strings.ToLower(keys[i])
			zkey := nameZKey(name)
			addrs := s.client.ZRange(ctx, zkey, 0, -1)
			if err := addrs.Err(); err != nil && err != redis.Nil {
				return nil, 0, 0, fmt.Errorf("failed to ZRANGE zkey %s: %w", zkey, err)
			}
			for _, a := range addrs.Val() {
				addressSet[a] = struct{}{}
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}

	// Все адреса
	allAddresses := make([]string, 0, len(addressSet))
	for a := range addressSet {
		allAddresses = append(allAddresses, a)
	}
	sort.Strings(allAddresses)

	// Пагинация
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 100
	} else if pageSize > 1000 {
		pageSize = 1000
	}

	totalCount := uint32(len(allAddresses))
	var totalPages int32
	if totalCount == 0 {
		return []models.SOLContract{}, 0, 0, nil
	}
	totalPages = int32((int(totalCount) + int(pageSize) - 1) / int(pageSize))

	start := int((int64(page) - 1) * int64(pageSize))
	end := start + int(pageSize)
	if start >= len(allAddresses) {
		return []models.SOLContract{}, totalCount, totalPages, nil
	}
	if end > len(allAddresses) {
		end = len(allAddresses)
	}
	pageAddresses := allAddresses[start:end]

	// MGET контрактов
	keys := make([]string, len(pageAddresses))
	for i, addr := range pageAddresses {
		keys[i] = fmt.Sprintf("%s:%s:%s", solKeyPrefix, contractType, addr)
	}
	results, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, 0, 0, fmt.Errorf("failed to get contracts: %w", err)
	}

	contracts := make([]models.SOLContract, 0, len(results))
	for i, result := range results {
		if result == nil {
			continue
		}
		strVal, ok := result.(string)
		if !ok {
			log.Warn("invalid type for contract", "index", i)
			continue
		}
		var c models.SOLContract
		if err := json.Unmarshal([]byte(strVal), &c); err != nil {
			log.Warn("failed to unmarshal contract", "index", i, "error", err)
			continue
		}
		contracts = append(contracts, c)
	}

	return contracts, totalCount, totalPages, nil
}

// CleanupNameIndex удаляет адрес из индексов старого имени (Set и ZSET)
func (s *Store) CleanupNameIndex(ctx context.Context, oldLowerName string, address string) error {
	if oldLowerName == "" || address == "" {
		return nil
	}
	pipe := s.client.Pipeline()
	pipe.SRem(ctx, solNamePrefix+oldLowerName, address)
	pipe.ZRem(ctx, nameZKey(oldLowerName), address)
	_, err := pipe.Exec(ctx)
	return err
}

// --- Ingest state helpers ---

func ingestBase(source string) string      { return "jup:ingest:" + source }
func ingestBufKey(source string) string    { return ingestBase(source) + ":buf" }
func ingestCursorKey(source string) string { return ingestBase(source) + ":cursor" }
func ingestTotalKey(source string) string  { return ingestBase(source) + ":total" }

// IngestReset удаляет состояние и буфер
func (s *Store) IngestReset(ctx context.Context, source string) error {
	pipe := s.client.Pipeline()
	pipe.Del(ctx, ingestBufKey(source))
	pipe.Del(ctx, ingestCursorKey(source))
	pipe.Del(ctx, ingestTotalKey(source))
	_, err := pipe.Exec(ctx)
	return err
}

// IngestAppendBuf RPUSH json-строки в буфер
func (s *Store) IngestAppendBuf(ctx context.Context, source string, items []string) error {
	if len(items) == 0 {
		return nil
	}
	key := ingestBufKey(source)
	const chunkSize = 5000
	for i := 0; i < len(items); i += chunkSize {
		end := i + chunkSize
		if end > len(items) {
			end = len(items)
		}
		chunk := items[i:end]
		vals := make([]interface{}, len(chunk))
		for j := range chunk {
			vals[j] = chunk[j]
		}
		if err := s.client.RPush(ctx, key, vals...).Err(); err != nil {
			return err
		}
	}
	return nil
}

// IngestSetCursorTotal устанавливает cursor и total
func (s *Store) IngestSetCursorTotal(ctx context.Context, source string, cursor int, total int) error {
	pipe := s.client.Pipeline()
	pipe.Set(ctx, ingestCursorKey(source), cursor, 0)
	pipe.Set(ctx, ingestTotalKey(source), total, 0)
	_, err := pipe.Exec(ctx)
	return err
}

// IngestGetCursorTotal читает cursor и total
func (s *Store) IngestGetCursorTotal(ctx context.Context, source string) (int, int, error) {
	pipe := s.client.Pipeline()
	c := pipe.Get(ctx, ingestCursorKey(source))
	t := pipe.Get(ctx, ingestTotalKey(source))
	_, _ = pipe.Exec(ctx)
	cursor, _ := c.Int()
	total, _ := t.Int()
	return cursor, total, nil
}

// IngestReadBatch читает диапазон из буфера
func (s *Store) IngestReadBatch(ctx context.Context, source string, start, stop int64) ([]string, error) {
	vals, err := s.client.LRange(ctx, ingestBufKey(source), start, stop).Result()
	if err == redis.Nil {
		return []string{}, nil
	}
	return vals, err
}

// IngestBufLen возвращает длину буфера
func (s *Store) IngestBufLen(ctx context.Context, source string) (int, error) {
	l, err := s.client.LLen(ctx, ingestBufKey(source)).Result()
	if err == redis.Nil {
		return 0, nil
	}
	return int(l), err
}
