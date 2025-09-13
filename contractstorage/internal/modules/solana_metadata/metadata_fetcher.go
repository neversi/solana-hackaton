package solana_metadata

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
)

const (
	// Адрес Token Metadata Program
	MetadataProgramID = "metaqbxxUerdq28cj1RbAWkYQm3ybzjb6a8bt518x1s"

	// Время кеширования изображений (24 часа)
	ImageCacheTTL = 24 * time.Hour
)

// MetadataFetcher отвечает за получение метаданных токенов Solana
type MetadataFetcher struct {
	rpcClient  *rpc.Client
	httpClient *http.Client
	logger     scratchLogger.Logger
	imageCache map[string]*models.TokenImageCache
}

// NewMetadataFetcher создает новый экземпляр MetadataFetcher
func NewMetadataFetcher(rpcEndpoint string, logger scratchLogger.Logger) *MetadataFetcher {
	return &MetadataFetcher{
		rpcClient: rpc.New(rpcEndpoint),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger:     logger,
		imageCache: make(map[string]*models.TokenImageCache),
	}
}

// GetMetadataPDA вычисляет PDA адрес для метаданных токена
func (f *MetadataFetcher) GetMetadataPDA(mintAddress string) (solana.PublicKey, error) {
	mintPubkey, err := solana.PublicKeyFromBase58(mintAddress)
	if err != nil {
		return solana.PublicKey{}, fmt.Errorf("invalid mint address: %w", err)
	}

	metadataProgramPubkey, err := solana.PublicKeyFromBase58(MetadataProgramID)
	if err != nil {
		return solana.PublicKey{}, fmt.Errorf("invalid metadata program ID: %w", err)
	}

	seeds := [][]byte{
		[]byte("metadata"),
		metadataProgramPubkey.Bytes(),
		mintPubkey.Bytes(),
	}

	pda, _, err := solana.FindProgramAddress(seeds, metadataProgramPubkey)
	if err != nil {
		return solana.PublicKey{}, fmt.Errorf("failed to find PDA: %w", err)
	}

	return pda, nil
}

// GetTokenMetadata получает метаданные токена из блокчейна
func (f *MetadataFetcher) GetTokenMetadata(ctx context.Context, mintAddress string) (*models.SolanaTokenMetadata, error) {
	metadataPDA, err := f.GetMetadataPDA(mintAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata PDA: %w", err)
	}

	accountInfo, err := f.rpcClient.GetAccountInfo(ctx, metadataPDA)
	if err != nil {
		return nil, fmt.Errorf("failed to get account info: %w", err)
	}

	if accountInfo == nil || accountInfo.Value == nil {
		return nil, fmt.Errorf("metadata account not found")
	}

	data := accountInfo.Value.Data.GetBinary()
	if len(data) == 0 {
		return nil, fmt.Errorf("empty metadata account data")
	}

	metadata, err := f.parseMetadataAccount(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return metadata, nil
}

// parseMetadataAccount парсит данные аккаунта метаданных
func (f *MetadataFetcher) parseMetadataAccount(data []byte) (*models.SolanaTokenMetadata, error) {
	if len(data) < 1 {
		return nil, fmt.Errorf("data too short")
	}

	reader := bytes.NewReader(data)

	// Читаем key (1 байт)
	var key uint8
	if err := binary.Read(reader, binary.LittleEndian, &key); err != nil {
		return nil, fmt.Errorf("failed to read key: %w", err)
	}

	// Читаем update_authority (32 байта)
	updateAuthorityBytes := make([]byte, 32)
	if _, err := reader.Read(updateAuthorityBytes); err != nil {
		return nil, fmt.Errorf("failed to read update authority: %w", err)
	}
	updateAuthority := solana.PublicKeyFromBytes(updateAuthorityBytes).String()

	// Читаем mint (32 байта)
	mintBytes := make([]byte, 32)
	if _, err := reader.Read(mintBytes); err != nil {
		return nil, fmt.Errorf("failed to read mint: %w", err)
	}
	mint := solana.PublicKeyFromBytes(mintBytes).String()

	// Читаем длину имени
	var nameLen uint32
	if err := binary.Read(reader, binary.LittleEndian, &nameLen); err != nil {
		return nil, fmt.Errorf("failed to read name length: %w", err)
	}

	// Читаем имя
	nameBytes := make([]byte, nameLen)
	if _, err := reader.Read(nameBytes); err != nil {
		return nil, fmt.Errorf("failed to read name: %w", err)
	}
	name := string(bytes.TrimRight(nameBytes, "\x00"))

	// Читаем длину символа
	var symbolLen uint32
	if err := binary.Read(reader, binary.LittleEndian, &symbolLen); err != nil {
		return nil, fmt.Errorf("failed to read symbol length: %w", err)
	}

	// Читаем символ
	symbolBytes := make([]byte, symbolLen)
	if _, err := reader.Read(symbolBytes); err != nil {
		return nil, fmt.Errorf("failed to read symbol: %w", err)
	}
	symbol := string(bytes.TrimRight(symbolBytes, "\x00"))

	// Читаем длину URI
	var uriLen uint32
	if err := binary.Read(reader, binary.LittleEndian, &uriLen); err != nil {
		return nil, fmt.Errorf("failed to read URI length: %w", err)
	}

	// Читаем URI
	uriBytes := make([]byte, uriLen)
	if _, err := reader.Read(uriBytes); err != nil {
		return nil, fmt.Errorf("failed to read URI: %w", err)
	}
	uri := string(bytes.TrimRight(uriBytes, "\x00"))

	// Читаем seller fee basis points
	var sellerFeeBP uint16
	if err := binary.Read(reader, binary.LittleEndian, &sellerFeeBP); err != nil {
		return nil, fmt.Errorf("failed to read seller fee: %w", err)
	}

	// Упрощенное чтение creators (можно расширить позже)
	var hasCreators uint8
	if err := binary.Read(reader, binary.LittleEndian, &hasCreators); err != nil {
		// Игнорируем ошибку, так как данные могут быть неполными
	}

	creators := make([]models.Creator, 0)
	if hasCreators == 1 && reader.Len() > 0 {
		var creatorsCount uint32
		if err := binary.Read(reader, binary.LittleEndian, &creatorsCount); err == nil {
			for i := uint32(0); i < creatorsCount && i < 5 && reader.Len() >= 34; i++ {
				creatorBytes := make([]byte, 32)
				if _, err := reader.Read(creatorBytes); err != nil {
					break
				}

				var verified uint8
				if err := binary.Read(reader, binary.LittleEndian, &verified); err != nil {
					break
				}

				var share uint8
				if err := binary.Read(reader, binary.LittleEndian, &share); err != nil {
					break
				}

				creators = append(creators, models.Creator{
					Address:  solana.PublicKeyFromBytes(creatorBytes).String(),
					Verified: verified == 1,
					Share:    share,
				})
			}
		}
	}

	return &models.SolanaTokenMetadata{
		Key:             key,
		UpdateAuthority: updateAuthority,
		Mint:            mint,
		Data: models.TokenMetadataData{
			Name:                 name,
			Symbol:               symbol,
			URI:                  uri,
			SellerFeeBasisPoints: sellerFeeBP,
			Creators:             creators,
		},
		PrimarySaleHappened: false, // Упрощено
		IsMutable:           true,  // Упрощено
	}, nil
}

// GetMetaplexMetadata загружает JSON метаданные из URI
func (f *MetadataFetcher) GetMetaplexMetadata(ctx context.Context, uri string) (*models.MetaplexMetadata, error) {
	if uri == "" {
		return nil, fmt.Errorf("empty URI")
	}

	// Пытаемся заменить недоступные IPFS гейтвеи на рабочие
	uri = f.fixIPFSGateway(uri)

	req, err := http.NewRequestWithContext(ctx, "GET", uri, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	var metadata models.MetaplexMetadata
	if err := json.NewDecoder(resp.Body).Decode(&metadata); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	return &metadata, nil
}

// fixIPFSGateway заменяет недоступные IPFS гейтвеи на рабочие
func (f *MetadataFetcher) fixIPFSGateway(uri string) string {
	// Список замен недоступных IPFS гейтвеев
	replacements := map[string]string{
		"https://cf-ipfs.com/ipfs/":          "https://ipfs.io/ipfs/",
		"https://cloudflare-ipfs.com/ipfs/":  "https://ipfs.io/ipfs/",
		"https://gateway.pinata.cloud/ipfs/": "https://ipfs.io/ipfs/",
	}

	for old, new := range replacements {
		if len(uri) > len(old) && uri[:len(old)] == old {
			return new + uri[len(old):]
		}
	}

	return uri
}

// GetTokenImage получает URL изображения токена с кешированием
func (f *MetadataFetcher) GetTokenImage(ctx context.Context, mintAddress string) (string, error) {
	// Проверяем кеш
	if cached, exists := f.imageCache[mintAddress]; exists {
		if time.Now().Before(cached.ExpiresAt) {
			return cached.ImageURL, nil
		}
		// Удаляем устаревший кеш
		delete(f.imageCache, mintAddress)
	}

	// Получаем метаданные токена
	metadata, err := f.GetTokenMetadata(ctx, mintAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get token metadata: %w", err)
	}

	if metadata.Data.URI == "" {
		return "", fmt.Errorf("no metadata URI found")
	}

	// Загружаем Metaplex метаданные
	metaplexData, err := f.GetMetaplexMetadata(ctx, metadata.Data.URI)
	if err != nil {
		return "", fmt.Errorf("failed to get Metaplex metadata: %w", err)
	}

	imageURL := metaplexData.Image
	if imageURL == "" {
		return "", fmt.Errorf("no image URL found in metadata")
	}

	// Кешируем результат
	f.imageCache[mintAddress] = &models.TokenImageCache{
		Address:     mintAddress,
		ImageURL:    imageURL,
		MetadataURI: metadata.Data.URI,
		CachedAt:    time.Now(),
		ExpiresAt:   time.Now().Add(ImageCacheTTL),
	}

	return imageURL, nil
}

// GetTokenImageWithFallback получает URL изображения с fallback логикой
func (f *MetadataFetcher) GetTokenImageWithFallback(ctx context.Context, mintAddress string) string {
	imageURL, err := f.GetTokenImage(ctx, mintAddress)
	if err != nil {
		f.logger.GetSlogLogger().Warn("Failed to get token image", "mint", mintAddress, "error", err)
		return ""
	}
	return imageURL
}

// ClearExpiredCache очищает устаревший кеш
func (f *MetadataFetcher) ClearExpiredCache() {
	now := time.Now()
	for address, cached := range f.imageCache {
		if now.After(cached.ExpiresAt) {
			delete(f.imageCache, address)
		}
	}
}

// GetTokenNameFromMetaplex получает имя токена из Metaplex JSON
func (f *MetadataFetcher) GetTokenNameFromMetaplex(ctx context.Context, mintAddress string) (string, error) {
	metadata, err := f.GetTokenMetadata(ctx, mintAddress)
	if err != nil {
		return "", err
	}
	if metadata == nil || metadata.Data.URI == "" {
		return "", fmt.Errorf("no metadata URI found")
	}
	mp, err := f.GetMetaplexMetadata(ctx, metadata.Data.URI)
	if err != nil {
		return "", err
	}
	return mp.Name, nil
}
