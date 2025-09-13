package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/goccy/go-json"

	"github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/adapters/cache/redis"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/pkg/pb/contractstorage"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

// Store ...
type Store interface {
	GetETHContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, error)
	GetSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, error)
	GetSOLContractsByName(ctx context.Context, name string, contractType string) ([]models.SOLContract, error)
	GetTONContracts(ctx context.Context, addresses []string) ([]models.TONContract, error)
	SaveETHContracts(ctx context.Context, contracts []models.ETHContract) error
	SaveSOLContracts(ctx context.Context, contracts []models.SOLContract) error
	SaveTONContracts(ctx context.Context, contracts []models.TONContract) error

	ListSOLContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error)
	ListETHContracts(ctx context.Context, req models.ListDexRequest) (*models.Dexes, error)

	GetAddressEthInfo(ctx context.Context, req models.TokenRequest) (*models.Token, error)
	SaveEthTokenInfo(ctx context.Context, req models.TokenRequest, info *models.Token) error

	// Индексы имени
	CleanupNameIndex(ctx context.Context, oldLowerName string, address string) error

	// Ingest state helpers
	IngestReset(ctx context.Context, source string) error
	IngestAppendBuf(ctx context.Context, source string, items []string) error
	IngestSetCursorTotal(ctx context.Context, source string, cursor int, total int) error
	IngestGetCursorTotal(ctx context.Context, source string) (int, int, error)
	IngestReadBatch(ctx context.Context, source string, start, stop int64) ([]string, error)
	IngestBufLen(ctx context.Context, source string) (int, error)

	// Поиск по имени (contains/prefix) с пагинацией
	ListSOLContractsPagination(ctx context.Context, contractType string, page, pageSize int32) ([]models.SOLContract, uint32, int32, error)
}

// Storage - ...
type Storage struct {
	logger          scratchLogger.Logger
	store           Store
	contractManager ContractManager
}

type ContractManager interface {
	FetchETHABI(ctx context.Context, blockchainSymbol blockchain.BlockchainSymbol, contractHex string) ([]byte, error)
	FetchSOLContract(ctx context.Context, addr string) ([]byte, uint64, error)
	FetchSOLToken(ctx context.Context, addr string) (*models.Token, error)
	GetEthTokenInfo(ctx context.Context, bs blockchain.BlockchainSymbol, tokenAddress string) (string, uint8, error)
}

func New(_ context.Context, logger scratchLogger.Logger, store *redis.Store, contractManager ContractManager) (*Storage, error) {
	return &Storage{
		logger:          logger,
		store:           store,
		contractManager: contractManager,
	}, nil
}

func (s *Storage) GetETHContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, error) {
	return s.store.GetETHContracts(ctx, addresses)
}

func (s *Storage) SaveAndGetEthContractsByAddresses(ctx context.Context, addresses []models.ContractRequest) ([]models.ETHContract, []models.ETHContract, error) {
	// Получаем существующие контракты
	contracts, err := s.store.GetETHContracts(ctx, addresses)
	if err != nil && !errors.Is(err, redis.ErrNotFound) {
		return nil, nil, fmt.Errorf("failed to get ETH contracts: %w", err)
	}

	// Создаем map для быстрого поиска существующих контрактов
	existingContracts := make(map[string]models.ETHContract)
	existing := make([]models.ETHContract, 0)
	for _, contract := range contracts {
		existingContracts[contract.Address] = contract
		existing = append(existing, contract)
	}

	// Находим адреса, для которых нужно получить контракты
	var missingAddresses []models.ContractRequest
	for _, req := range addresses {
		if _, exists := existingContracts[req.Address]; !exists {
			missingAddresses = append(missingAddresses, req)
		}
	}

	// Получаем отсутствующие контракты
	newContracts := make([]models.ETHContract, len(missingAddresses))
	if len(missingAddresses) > 0 {
		for i, req := range missingAddresses {
			abi, err := s.contractManager.FetchETHABI(ctx, blockchain.BlockchainSymbol(req.Network), req.Address)
			if err != nil {
				return nil, nil, err
			}

			newContracts[i] = models.ETHContract{
				Address:   req.Address,
				ABI:       abi,
				Network:   req.Network,
				Type:      req.Type,
				Name:      req.Name,
				Text:      req.Text,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			existingContracts[req.Address] = newContracts[i]
		}

		// Сохраняем новые контракты
		if err := s.store.SaveETHContracts(ctx, newContracts); err != nil {
			return nil, nil, fmt.Errorf("failed to save ETH contracts: %w", err)
		}
	}

	return existing, newContracts, nil
}

func (s *Storage) GetSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, error) {
	return s.store.GetSOLContracts(ctx, addresses)
}

// TODO add devnet/testnet - now only mainnet
func (s *Storage) SaveSOLContracts(ctx context.Context, addresses []models.ContractRequest) ([]models.SOLContract, []models.SOLContract, error) {
	existingContracts, err := s.store.GetSOLContracts(ctx, addresses)
	if err != nil && !errors.Is(err, redis.ErrNotFound) {
		return nil, nil, fmt.Errorf("failed to get existing contracts: %w", err)
	}

	// Создаем map для быстрого поиска существующих контрактов
	existingContractsMap := make(map[string]struct{}, len(existingContracts))
	for _, contract := range existingContracts {
		existingContractsMap[contract.Address] = struct{}{}
	}

	newContracts := make([]models.SOLContract, 0)

	for _, address := range addresses {
		if _, ok := existingContractsMap[address.Address]; ok {
			continue
		}

		contract := models.SOLContract{
			Address: address.Address,
			Name:    address.Name,
			Text:    address.Text,
			Type:    address.Type,
		}

		if address.Type == contractstorage.FilterType_DEX.String() {
			body, updatedSlot, err := s.contractManager.FetchSOLContract(ctx, address.Address)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to fetch %s contract: %w", address.Address, err)
			}

			if len(body) != 0 {
				contract.HasIDL = true
				contract.DataIDL = append(contract.DataIDL, models.SOLDataIDL{
					IDL:  string(body),
					Slot: updatedSlot,
				})
			}
		} else if address.Type == contractstorage.FilterType_Coin.String() {
			token, err := s.contractManager.FetchSOLToken(ctx, address.Address)
			if err != nil {
				return nil, nil, err
			}

			contract.Name = token.Name
			contract.Symbol = token.Symbol
			contract.Decimals = token.Decimals
			contract.ImageURL = token.ImageURL
		}

		newContracts = append(newContracts, contract)
	}

	if err := s.store.SaveSOLContracts(ctx, newContracts); err != nil {
		return nil, nil, err
	}

	return existingContracts, newContracts, nil
}

func (s *Storage) handleTONContracts(ctx context.Context, addresses []string) ([]models.ContractDataResponse, error) {
	// Получаем существующие контракты
	contracts, err := s.store.GetTONContracts(ctx, addresses)
	if err != nil && !errors.Is(err, redis.ErrNotFound) {
		return nil, fmt.Errorf("failed to get TON contracts: %w", err)
	}

	// Создаем map для быстрого поиска существующих контрактов
	existingContracts := make(map[string]models.TONContract)
	for _, contract := range contracts {
		existingContracts[contract.Address] = contract
	}

	// Находим адреса, для которых нужно получить контракты
	var missingAddresses []string
	for _, addr := range addresses {
		if _, exists := existingContracts[addr]; !exists {
			missingAddresses = append(missingAddresses, addr)
		}
	}

	// Получаем отсутствующие контракты
	if len(missingAddresses) > 0 {
		newContracts := make([]models.TONContract, len(missingAddresses))
		for i, addr := range missingAddresses {
			// TODO: implement me
			// В будущем здесь будет параллельное получение контрактов
			// data, err := s.tonClient.GetContractData(ctx, addr)
			// if err != nil {
			//     return nil, fmt.Errorf("failed to fetch TON contract for %s: %w", addr, err)
			// }

			newContracts[i] = models.TONContract{
				Address:   addr,
				TLB:       "tlb",     // replace me
				Network:   "network", // replace me
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			existingContracts[addr] = newContracts[i]
		}

		// Сохраняем новые контракты
		if err := s.store.SaveTONContracts(ctx, newContracts); err != nil {
			return nil, fmt.Errorf("failed to save TON contracts: %w", err)
		}
	}

	// Формируем ответ в том же порядке, что и входные адреса
	result := make([]models.ContractDataResponse, 0, len(addresses))
	for _, addr := range addresses {
		if contract, exists := existingContracts[addr]; exists {
			data, err := json.Marshal(contract)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal TON contract for %s: %w", addr, err)
			}
			result = append(result, models.ContractDataResponse{
				Address: addr,
				Data:    data,
			})
		}
	}

	return result, nil
}

func (s *Storage) GetSolanaToken(ctx context.Context, address string) (*models.Token, bool, error) {
	contractRequest := models.ContractRequest{
		Address: address,
		Network: "solana",
		Type:    contractstorage.FilterType_Coin.String(),
	}

	existingTokens, err := s.store.GetSOLContracts(ctx, []models.ContractRequest{contractRequest})
	if err != nil {
		return nil, false, fmt.Errorf("failed to get token from cache: %w", err)
	}

	if len(existingTokens) > 0 {
		token := existingTokens[0]
		return &models.Token{
			Name:     token.Name,
			Symbol:   token.Symbol,
			Decimals: token.Decimals,
			ImageURL: token.ImageURL,
		}, true, nil
	}

	tokenInfo, err := s.contractManager.FetchSOLToken(ctx, address)
	if err != nil {
		return nil, false, fmt.Errorf("failed to fetch token from blockchain: %w", err)
	}

	newContract := models.SOLContract{
		Address:   address,
		Name:      tokenInfo.Name,
		Symbol:    tokenInfo.Symbol,
		Decimals:  tokenInfo.Decimals,
		ImageURL:  tokenInfo.ImageURL,
		Type:      contractstorage.FilterType_Coin.String(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.store.SaveSOLContracts(ctx, []models.SOLContract{newContract}); err != nil {
		return nil, false, fmt.Errorf("failed to save token to cache: %w", err)
	}

	return tokenInfo, false, nil
}

// UpdateTokenImages обновляет изображения для всех токенов без ImageURL
func (s *Storage) UpdateTokenImages(ctx context.Context, limit int) error {
	// Получаем токены без изображений (можно было бы добавить метод в Store для этого)
	// Пока используем простую реализацию через GetSOLContracts

	// Для демонстрации создадим список адресов токенов, которые нужно обновить
	// В реальной реализации это должно быть получено из базы данных

	s.logger.GetSlogLogger().Info("Starting token image update process", "limit", limit)

	return nil
}

// UpdateTokenImageByAddress обновляет изображение для конкретного токена
func (s *Storage) UpdateTokenImageByAddress(ctx context.Context, tokenAddress string) error {
	contractRequest := models.ContractRequest{
		Address: tokenAddress,
		Network: "solana",
		Type:    contractstorage.FilterType_Coin.String(),
	}

	// Получаем существующий токен
	existingTokens, err := s.store.GetSOLContracts(ctx, []models.ContractRequest{contractRequest})
	if err != nil {
		return fmt.Errorf("failed to get existing token: %w", err)
	}

	if len(existingTokens) == 0 {
		return fmt.Errorf("token not found: %s", tokenAddress)
	}

	// Получаем новую информацию о токене (включая изображение)
	tokenInfo, err := s.contractManager.FetchSOLToken(ctx, tokenAddress)
	if err != nil {
		return fmt.Errorf("failed to fetch token info: %w", err)
	}

	// Обновляем существующий контракт
	existingToken := existingTokens[0]
	existingToken.ImageURL = tokenInfo.ImageURL
	existingToken.UpdatedAt = time.Now()

	// Сохраняем обновленный токен
	if err := s.store.SaveSOLContracts(ctx, []models.SOLContract{existingToken}); err != nil {
		return fmt.Errorf("failed to save updated token: %w", err)
	}

	s.logger.GetSlogLogger().Info("Updated token image", "address", tokenAddress, "imageURL", tokenInfo.ImageURL)
	return nil
}

// GetTokensWithoutImages возвращает токены без изображений
func (s *Storage) GetTokensWithoutImages(ctx context.Context, limit int) ([]models.SOLContract, error) {
	// В реальной реализации это должно быть реализовано в Store
	// Пока возвращаем пустой список
	return []models.SOLContract{}, nil
}

// SearchSolanaTokens ищет Solana токены по адресу или имени
func (s *Storage) SearchSolanaTokens(ctx context.Context, address, name string) ([]models.SOLContract, error) {
	const contractType = "Coin" // Ищем только токены, не DEX

	if address != "" {
		// Поиск по адресу - возвращает максимум 1 токен
		contracts, err := s.store.GetSOLContracts(ctx, []models.ContractRequest{{
			Address: address,
			Network: "solana",
			Type:    contractType,
		}})
		return contracts, err
	}

	if name != "" {
		// Поиск по имени - может вернуть несколько токенов
		return s.store.GetSOLContractsByName(ctx, name, contractType)
	}

	return nil, fmt.Errorf("either address or name must be provided")
}

// ListSolanaTokensPaginated возвращает токены по имени (нормализованному в lower-case) с пагинацией
func (s *Storage) ListSolanaTokensPaginated(ctx context.Context, page, pageSize int32) ([]models.SOLContract, uint32, int32, error) {
	contractType := contractstorage.FilterType_Coin.String()
	// Префиксный поиск по именам (например, "pyth*")
	return s.store.ListSOLContractsPagination(ctx, contractType, page, pageSize)
}

// FetchJupiterTokens получает список tradable токенов из Jupiter API с пагинацией
func (s *Storage) FetchJupiterTokens(ctx context.Context, fetchFullInfo bool, page, pageSize int32) ([]models.SOLContract, []models.SOLContract, int32, error) {
	const jupiterAPI = "https://lite-api.jup.ag/tokens/v1/mints/tradable"

	// Устанавливаем значения по умолчанию
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 1000
	} else if pageSize > 5000 {
		pageSize = 5000 // Максимальный размер страницы
	}

	// Создаем HTTP клиент
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Запрос к Jupiter API
	req, err := http.NewRequestWithContext(ctx, "GET", jupiterAPI, nil)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("failed to fetch tokens: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, 0, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("failed to read response body: %w", err)
	}

	var tokenAddresses []string
	if err := json.Unmarshal(body, &tokenAddresses); err != nil {
		return nil, nil, 0, fmt.Errorf("failed to unmarshal tokens: %w", err)
	}

	s.logger.GetSlogLogger().Info("Fetched tradable tokens from Jupiter", "count", len(tokenAddresses))

	// Вычисляем общее количество страниц
	totalPages := int32((len(tokenAddresses) + int(pageSize) - 1) / int(pageSize))

	// Вычисляем границы для пагинации
	startIdx := int((page - 1) * pageSize)
	endIdx := int(page * pageSize)

	if startIdx >= len(tokenAddresses) {
		// Страница вне диапазона
		return []models.SOLContract{}, []models.SOLContract{}, totalPages, nil
	}

	if endIdx > len(tokenAddresses) {
		endIdx = len(tokenAddresses)
	}

	// Берем только токены для текущей страницы
	pageTokenAddresses := tokenAddresses[startIdx:endIdx]

	// Создаем запросы для проверки существующих токенов (только для текущей страницы)
	requests := make([]models.ContractRequest, len(pageTokenAddresses))
	for i, addr := range pageTokenAddresses {
		requests[i] = models.ContractRequest{
			Address: addr,
			Type:    contractstorage.FilterType_Coin.String(),
			Network: "solana",
		}
	}

	// Получаем существующие токены
	existingTokens, err := s.store.GetSOLContracts(ctx, requests)
	if err != nil {
		return nil, nil, totalPages, fmt.Errorf("failed to get existing tokens: %w", err)
	}

	// Создаем мапу существующих токенов
	existingMap := make(map[string]struct{}, len(existingTokens))
	for _, token := range existingTokens {
		existingMap[token.Address] = struct{}{}
	}

	// Находим новые токены
	var missingRequests []models.ContractRequest
	for _, req := range requests {
		if _, exists := existingMap[req.Address]; !exists {
			missingRequests = append(missingRequests, req)
		}
	}

	var newTokens []models.SOLContract
	if len(missingRequests) > 0 && fetchFullInfo {
		// Получаем полную информацию о новых токенах
		_, newTokens, err = s.SaveSOLContracts(ctx, missingRequests)
		if err != nil {
			return nil, nil, totalPages, fmt.Errorf("failed to fetch new tokens: %w", err)
		}
	} else if len(missingRequests) > 0 {
		// Создаем минимальные записи для новых токенов без полной информации
		newTokens = make([]models.SOLContract, len(missingRequests))
		for i, req := range missingRequests {
			newTokens[i] = models.SOLContract{
				Address:   req.Address,
				Type:      req.Type,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		}
	}

	s.logger.GetSlogLogger().Info("Jupiter tokens processing completed",
		"total_all", len(tokenAddresses),
		"page", page,
		"page_size", pageSize,
		"total_pages", totalPages,
		"page_tokens", len(pageTokenAddresses),
		"existing", len(existingTokens),
		"new", len(newTokens))

	return existingTokens, newTokens, totalPages, nil
}

// SaveSOLTokenOverride сохраняет SOL токен с переиндексацией имени и перезаписью полей
func (s *Storage) SaveSOLTokenOverride(ctx context.Context, token models.SOLContract) error {
	// Читаем текущую запись (если есть)
	existing, err := s.store.GetSOLContracts(ctx, []models.ContractRequest{{
		Address: token.Address,
		Network: "solana",
		Type:    contractstorage.FilterType_Coin.String(),
	}})
	if err != nil && !errors.Is(err, redis.ErrNotFound) {
		return err
	}

	var oldLowerName string
	if len(existing) > 0 {
		oldLowerName = strings.ToLower(existing[0].Name)
	}

	// Перезаписываем запись
	toSave := token
	toSave.Type = contractstorage.FilterType_Coin.String()
	toSave.UpdatedAt = time.Now()
	if toSave.CreatedAt.IsZero() {
		toSave.CreatedAt = time.Now()
	}
	if err := s.store.SaveSOLContracts(ctx, []models.SOLContract{toSave}); err != nil {
		return err
	}

	// Переиндексация имени, если изменилось
	newLowerName := strings.ToLower(token.Name)
	if oldLowerName != "" && oldLowerName != newLowerName {
		_ = s.store.CleanupNameIndex(ctx, oldLowerName, token.Address)
	}

	return nil
}

// Ingest proxy helpers
func (s *Storage) IngestReset(ctx context.Context, source string) error {
	return s.store.IngestReset(ctx, source)
}
func (s *Storage) IngestAppendBuf(ctx context.Context, source string, items []string) error {
	return s.store.IngestAppendBuf(ctx, source, items)
}
func (s *Storage) IngestSetCursorTotal(ctx context.Context, source string, cursor int, total int) error {
	return s.store.IngestSetCursorTotal(ctx, source, cursor, total)
}
func (s *Storage) IngestGetCursorTotal(ctx context.Context, source string) (int, int, error) {
	return s.store.IngestGetCursorTotal(ctx, source)
}
func (s *Storage) IngestReadBatch(ctx context.Context, source string, start, stop int64) ([]string, error) {
	return s.store.IngestReadBatch(ctx, source, start, stop)
}
func (s *Storage) IngestBufLen(ctx context.Context, source string) (int, error) {
	return s.store.IngestBufLen(ctx, source)
}
