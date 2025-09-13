package contractfetcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/goccy/go-json"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/neversi/solana-hackaton/common/blockchain"
	bs "github.com/neversi/solana-hackaton/common/blockchain"
	"github.com/neversi/solana-hackaton/contractstorage/internal/models"
	"github.com/neversi/solana-hackaton/contractstorage/internal/modules/solana_metadata"
	ethclient "gitlab.owlidar.com/owl/scratch/pkg/ethereum"
	scratchLogger "gitlab.owlidar.com/owl/scratch/pkg/logger"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

var ErrNotContract = errors.New("provided address is not a contract")

type SOLContractIDL struct {
	IDL         []byte
	UpdatedSlot uint64 // 1 means that it is not updateble program
}

type EthContractFetcherConfig struct {
	EthAPIKey  string
	BaseAPIKey string
	BSCAPIKey  string
	Timeout    time.Duration
}

type ContractFetcher struct {
	httpClient        *http.Client
	solCli            *osolana.SolanaClient
	cfg               EthContractFetcherConfig
	blockchainClients map[bs.BlockchainSymbol]*ethclient.BlockchainClient
	metadataFetcher   *solana_metadata.MetadataFetcher

	// Кеш списка Jupiter токенов
	jupiterTokenMap  map[string]jupiterTokenItem // key: mint address (base58)
	jupiterLastFetch time.Time
}

type jupiterTokenItem struct {
	Address  string `json:"address"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Decimals int    `json:"decimals"`
	LogoURI  string `json:"logoURI"`
}

const (
	jupiterStrictURL = "https://token.jup.ag/strict"
	jupiterCacheTTL  = 1 * time.Hour
	jupiterSearchV2  = "https://lite-api.jup.ag/tokens/v2/search"
)

func NewContractFetcher(
	cfg EthContractFetcherConfig,
	solCli *osolana.SolanaClient,
	blockchainClients map[bs.BlockchainSymbol]*ethclient.BlockchainClient,
	logger scratchLogger.Logger,
	solanaRPCEndpoint string,
) *ContractFetcher {
	return &ContractFetcher{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		solCli:            solCli,
		blockchainClients: blockchainClients,
		metadataFetcher:   solana_metadata.NewMetadataFetcher(solanaRPCEndpoint, logger),
		jupiterTokenMap:   make(map[string]jupiterTokenItem),
	}
}

func (cf *ContractFetcher) FetchETHABI(ctx context.Context, blockchainSymbol blockchain.BlockchainSymbol, contractHex string) ([]byte, error) {
	var urlString string

	switch blockchainSymbol {
	case blockchain.EthereumSymbol:
		urlString = fmt.Sprintf("https://api.etherscan.io/api?module=contract&action=getabi&address=%s&apikey=%s", contractHex, cf.cfg.EthAPIKey)
	case blockchain.BaseSymbol:
		urlString = fmt.Sprintf("https://api.basescan.org/api?module=contract&action=getabi&address=%s&apikey=%s", contractHex, cf.cfg.BaseAPIKey)
	case blockchain.BinanceSymbol:
		urlString = fmt.Sprintf("https://api.bscscan.com/api?module=contract&action=getabi&address=%s&apikey=%s", contractHex, cf.cfg.BSCAPIKey)
	default:
		return nil, errors.New("unsupported blockchain symbol")
	}

	payload, err := cf.FetchContract(ctx, urlString)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

func (cf *ContractFetcher) FetchContract(ctx context.Context, urlString string) ([]byte, error) {
	rsp, err := cf.httpClient.Get(urlString)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	data, err := io.ReadAll(rsp.Body)
	if err != nil {
		return nil, err
	}

	obj := make(map[string]interface{})
	err = json.Unmarshal(data, &obj)
	if err != nil {
		return nil, err
	}

	resultObj := obj["result"]
	resultData, err := json.Marshal(resultObj)
	if err != nil {
		return nil, err
	}

	resultReplaced := bytes.ReplaceAll(resultData, []byte("\\"), []byte(""))

	return resultReplaced[1 : len(resultReplaced)-1], nil
}

func (cf *ContractFetcher) FetchFileABI(path string) (abi.ABI, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return abi.ABI{}, err
	}

	return cf.parseABI(data)
}

func (cf *ContractFetcher) parseABI(data []byte) (abi.ABI, error) {
	var a abi.ABI
	err := json.Unmarshal(data, &a)
	if err != nil {
		return abi.ABI{}, err
	}

	return a, nil
}

func (cf *ContractFetcher) FetchSOLContract(ctx context.Context, addr string) ([]byte, uint64, error) {
	acc, err := solana.PublicKeyFromBase58(addr)
	if err != nil {
		return nil, 0, err
	}

	meta, err := cf.solCli.GetProgramMeta(ctx, acc)
	if err != nil {
		return nil, 0, err
	}

	if meta == nil {
		body, err := cf.solCli.FetchContract(ctx, addr)
		if err != nil {
			return nil, 0, err
		}

		return body, 1, nil
	}

	if meta.DataAddress == nil {
		return nil, 0, ErrNotContract
	}

	dataMeta, err := cf.solCli.GetProgramMeta(ctx, *meta.DataAddress)
	if err != nil {
		return nil, 0, err
	}

	if dataMeta.Data == nil {
		return nil, 0, ErrNotContract
	}

	body, err := cf.solCli.FetchContract(ctx, addr)
	if err != nil {
		return nil, 0, err
	}

	return body, dataMeta.Data.Slot, nil
}

func (cf *ContractFetcher) FetchSOLToken(ctx context.Context, addr string) (*models.Token, error) {
	acc, err := solana.PublicKeyFromBase58(addr)
	if err != nil {
		return nil, err
	}

	mintData, err := cf.solCli.GetMintAccount(ctx, acc)
	if err != nil {
		return nil, err
	}

	var token *models.Token

	te, err := mintData.GetTokenExtensionMetadata()
	if err != nil {
		return nil, err
	}

	if te != nil {
		token = &models.Token{
			Name:     te.Name,
			Symbol:   te.Symbol,
			Decimals: mintData.Decimals,
		}
	} else {
		mp, err := mintData.GetMetadataPointer()
		if err != nil {
			return nil, err
		}

		if mp != nil && mp.MetadataAddress != nil {
			data, err := cf.solCli.GetAccountData(ctx, *mp.MetadataAddress, &rpc.GetAccountInfoOpts{
				Encoding:   solana.EncodingBase64,
				Commitment: rpc.CommitmentFinalized,
			})
			if err != nil {
				return nil, err
			}

			var meta osolana.Metadata

			if len(data.GetBinary()) == 0 {
				return nil, nil
			}

			if err := meta.Unpack(data.GetBinary()); err != nil {
				return nil, err
			}

			token = &models.Token{
				Name:     meta.GetName(),
				Symbol:   meta.Symbol,
				Decimals: mintData.Decimals,
			}
		} else {
			mintMetadata, err := cf.solCli.GetTokenMetadata(ctx, acc)
			if err != nil {
				return nil, err
			}

			if mintMetadata == nil {
				return nil, errors.New("mint metadata is not found")
			}

			token = &models.Token{
				Name:     mintMetadata.GetName(),
				Symbol:   mintMetadata.Symbol,
				Decimals: mintData.Decimals,
			}
		}
	}

	// Fallback имени через Jupiter token list, если on-chain имя пустое
	if token != nil && token.Name == "" {
		if jt, ok := cf.getJupiterToken(ctx, addr); ok {
			token.Name = jt.Name
			if token.Symbol == "" {
				token.Symbol = jt.Symbol
			}
			if token.Decimals == 0 && jt.Decimals >= 0 && jt.Decimals <= 255 {
				token.Decimals = uint8(jt.Decimals)
			}
			if token.ImageURL == "" {
				token.ImageURL = jt.LogoURI
			}
		}
	}

	// Доп. fallback: Jupiter Token API v2 /search — берём name/symbol по mint адресу
	if token != nil && (token.Name == "" || token.Symbol == "" || true) {
		if name, symbol, ok := cf.fetchJupiterSearchNameSymbol(ctx, addr); ok {
			if token.Name == "" && name != "" {
				token.Name = name
			}
			// Всегда обновляем symbol, если Jupiter вернул непустой
			if symbol != "" {
				token.Symbol = symbol
			}
		}
	}

	// Попытаемся получить изображение токена через Token Metadata Program
	if token != nil && token.ImageURL == "" && cf.metadataFetcher != nil {
		imageURL := cf.metadataFetcher.GetTokenImageWithFallback(ctx, addr)
		token.ImageURL = imageURL
	}

	return token, nil
}

// Загрузка и кэширование списка Jupiter токенов (strict)
func (cf *ContractFetcher) loadJupiterStrictIfNeeded(ctx context.Context) error {
	if time.Since(cf.jupiterLastFetch) < jupiterCacheTTL && len(cf.jupiterTokenMap) > 0 {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jupiterStrictURL, nil)
	if err != nil {
		return err
	}

	resp, err := cf.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jupiter strict http status: %d", resp.StatusCode)
	}

	var list []jupiterTokenItem
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return err
	}

	m := make(map[string]jupiterTokenItem, len(list))
	for _, it := range list {
		if it.Address == "" {
			continue
		}
		m[it.Address] = it
	}
	cf.jupiterTokenMap = m
	cf.jupiterLastFetch = time.Now()
	return nil
}

func (cf *ContractFetcher) getJupiterToken(ctx context.Context, addr string) (jupiterTokenItem, bool) {
	if err := cf.loadJupiterStrictIfNeeded(ctx); err != nil {
		return jupiterTokenItem{}, false
	}
	it, ok := cf.jupiterTokenMap[addr]
	return it, ok
}

func (cf *ContractFetcher) GetEthTokenInfo(ctx context.Context, bs blockchain.BlockchainSymbol, tokenAddress string) (string, uint8, error) {
	client, ok := cf.blockchainClients[bs]
	if !ok {
		return "", 0, fmt.Errorf("blockchain client not found for %s", bs)
	}

	s, d, err := client.GetTokenInfo(ctx, common.HexToAddress(tokenAddress))
	if err != nil {
		return "", 0, err
	}
	return s, d, nil
}

// fetchJupiterSearchNameSymbol обращается к https://lite-api.jup.ag/tokens/v2/search?query=<mint>
// и возвращает name/symbol для точного mint адреса.
func (cf *ContractFetcher) fetchJupiterSearchNameSymbol(ctx context.Context, mint string) (string, string, bool) {
	u, _ := url.Parse(jupiterSearchV2)
	q := u.Query()
	q.Set("query", mint)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", "", false
	}
	resp, err := cf.httpClient.Do(req)
	if err != nil {
		return "", "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", false
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", false
	}
	// Возможные форматы: массив объектов; объект с полем results или tokens
	type item struct {
		ID      string `json:"id"`
		Address string `json:"address"`
		Mint    string `json:"mint"`
		Name    string `json:"name"`
		Symbol  string `json:"symbol"`
	}
	var arr []item
	if err := json.Unmarshal(body, &arr); err != nil {
		var wrapper struct {
			Results []item `json:"results"`
			Tokens  []item `json:"tokens"`
		}
		if err2 := json.Unmarshal(body, &wrapper); err2 == nil {
			if len(wrapper.Results) > 0 {
				arr = wrapper.Results
			} else if len(wrapper.Tokens) > 0 {
				arr = wrapper.Tokens
			}
		} else {
			return "", "", false
		}
	}
	mintLower := strings.ToLower(mint)
	for _, it := range arr {
		addr := it.Address
		if addr == "" {
			addr = it.Mint
		}
		if addr == "" {
			addr = it.ID
		}
		if strings.ToLower(addr) == mintLower {
			return it.Name, it.Symbol, true
		}
	}
	return "", "", false
}
