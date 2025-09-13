package rpc

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/neversi/solana-hackaton/poller/internal/models"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

// USDT token mint address on Solana mainnet
const USDTMintAddress = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"

// Token Program IDs
var (
	TokenProgramID         = solana.MustPublicKeyFromBase58("TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA")
	AssociatedTokenProgram = solana.MustPublicKeyFromBase58("ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL")
	TokenProgram           = solana.MustPublicKeyFromBase58("TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA")
	Token22Program         = solana.MustPublicKeyFromBase58("TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb")
	ComputeBudgetProgram   = solana.MustPublicKeyFromBase58("ComputeBudget111111111111111111111111111111")
	ATokenProgram          = solana.MustPublicKeyFromBase58("ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL")
	SystemProgram          = solana.MustPublicKeyFromBase58("11111111111111111111111111111111")
)

// SolanaRPCClient handles Solana RPC operations and WebSocket subscriptions
type SolanaRPCClient struct {
	rpcClient     *rpc.Client
	wsClient      *ws.Client
	logger        *slog.Logger
	subscriptions map[string]*ws.AccountSubscription
	txUntil       map[string]models.Signature
	txUntilMu     sync.RWMutex
	subMutex      sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
}

func (c *SolanaRPCClient) GetTxUntil(account string) models.Signature {
	c.txUntilMu.RLock()
	defer c.txUntilMu.RUnlock()

	return c.txUntil[account]
}

func (c *SolanaRPCClient) SetTxUntil(account string, sig models.Signature) {
	c.txUntilMu.Lock()
	defer c.txUntilMu.Unlock()

	c.txUntil[account] = sig
}

// NewSolanaRPCClient creates a new Solana RPC client
func NewSolanaRPCClient(rpcEndpoint, wsEndpoint string, logger *slog.Logger) (*SolanaRPCClient, error) {
	if logger == nil {
		logger = slog.Default()
	}

	rpcClient := rpc.New(rpcEndpoint)

	wsClient, err := ws.Connect(context.Background(), wsEndpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &SolanaRPCClient{
		rpcClient:     rpcClient,
		wsClient:      wsClient,
		logger:        logger,
		subscriptions: make(map[string]*ws.AccountSubscription),
		txUntil:       make(map[string]models.Signature),
		ctx:           ctx,
		cancel:        cancel,
	}, nil
}

// Close closes all connections and cancels subscriptions
func (c *SolanaRPCClient) Close(_ context.Context) error {
	c.cancel()

	c.subMutex.Lock()
	for _, sub := range c.subscriptions {
		if sub != nil {
			sub.Unsubscribe()
		}
	}
	c.subscriptions = make(map[string]*ws.AccountSubscription)
	c.subMutex.Unlock()

	if c.wsClient != nil {
		c.wsClient.Close()
		return nil
	}
	return nil
}

// ListenToAccountTokenTransfers listens for token transfers for a specific account
// Returns a channel that receives models.TokenTransferEvent for incoming token transfers
func (c *SolanaRPCClient) ListenToAccountTokenTransfers(accountAddress string, tokenMint ...string) (<-chan *models.TokenTransferEvent, error) {
	account, err := solana.PublicKeyFromBase58(accountAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid account address: %w", err)
	}

	transferChan := make(chan *models.TokenTransferEvent, 100)

	// If no specific token mints provided, default to USDT
	mints := tokenMint
	if len(mints) == 0 {
		mints = []string{USDTMintAddress}
	}

	go c.listenForTokenTransfers(account, mints, transferChan)

	return transferChan, nil
}

// ListenToUSDTTransfers is a convenience method specifically for USDT transfers
func (c *SolanaRPCClient) ListenToUSDTTransfers(accountAddress string) (<-chan *models.TokenTransferEvent, error) {
	return c.ListenToAccountTokenTransfers(accountAddress, USDTMintAddress)
}

// listenForTokenTransfers handles the actual WebSocket subscription and transaction monitoring
func (c *SolanaRPCClient) listenForTokenTransfers(account solana.PublicKey, tokenMints []string, transferChan chan<- *models.TokenTransferEvent) {
	defer close(transferChan)

	c.logger.Info("Starting token transfer listener",
		"account", account.String(),
		"tokens", tokenMints)

	// Subscribe to account changes
	sub, err := c.wsClient.AccountSubscribe(
		account,
		rpc.CommitmentConfirmed,
	)
	if err != nil {
		c.logger.Error("Failed to subscribe to account", "error", err)
		return
	}

	c.subMutex.Lock()
	c.subscriptions[account.String()] = sub
	c.subMutex.Unlock()

	defer func() {
		c.subMutex.Lock()
		delete(c.subscriptions, account.String())
		c.subMutex.Unlock()
		sub.Unsubscribe()
	}()

	// Process account updates
	for {
		select {
		case <-c.ctx.Done():
			c.logger.Info("Token transfer listener stopping", "account", account.String())
			return
		default:
			got, err := sub.Recv(c.ctx)
			if err != nil {
				if err == ws.ErrSubscriptionClosed {
					c.logger.Info("WebSocket subscription closed", "account", account.String())
					return
				}
				c.logger.Error("Error receiving from subscription", "error", err, "account", account.String())
				continue
			}

			if got.Value.Data == nil {
				continue
			}

			c.logger.Debug("Received account update", "account", account.String(), "slot", got.Context.Slot)

			// Get recent transactions for this account
			c.processRecentTransactions(account, tokenMints, got.Context.Slot, transferChan)
		}
	}
}

// processRecentTransactions fetches and processes recent transactions for token transfers
func (c *SolanaRPCClient) processRecentTransactions(account solana.PublicKey, tokenMints []string, slot uint64, transferChan chan<- *models.TokenTransferEvent) {

	// Get signatures for address with options
	opts := &rpc.GetSignaturesForAddressOpts{
		Limit:      &[]int{1000}[0], // Get last 100 transactions
		Commitment: rpc.CommitmentConfirmed,
	}

	if sig := c.GetTxUntil(account.String()); sig.Sig != "" {
		txSignature := solana.SignatureFromBytes([]byte(sig.Sig))
		opts.Until = txSignature
	}

	signatures, err := c.rpcClient.GetSignaturesForAddressWithOpts(
		context.Background(),
		account,
		opts,
	)
	if err != nil {
		c.logger.Error("Failed to get signatures", "error", err)
		return
	}

	// Process each signature
	for _, sigInfo := range signatures {
		if c.GetTxUntil(account.String()).Sig == sigInfo.Signature.String() {
			break
		}
		if sigInfo.Err != nil {
			c.logger.Error("Failed to get transaction", "signature", sigInfo.Signature.String(), "error", sigInfo.Err)
			continue // Skip failed transactions
		}
	retry:
		// Get transaction details
		tx, err := c.rpcClient.GetTransaction(
			context.Background(),
			sigInfo.Signature,
			&rpc.GetTransactionOpts{
				Encoding:                       solana.EncodingBase64,
				Commitment:                     rpc.CommitmentConfirmed,
				MaxSupportedTransactionVersion: &rpc.MaxSupportedTransactionVersion1,
			},
		)
		if err != nil {
			c.logger.Error("Failed to get transaction", "signature", sigInfo.Signature.String(), "error", err)
			if strings.Contains(err.Error(), "Too many requests") {
				time.Sleep(200 * time.Millisecond)
				goto retry
			}
			continue
		}

		if tx == nil {
			c.logger.Error("Nil transaction received", "signature", sigInfo.Signature.String(), "error", sigInfo.Err)
			continue
		}

		// Parse token transfers from transaction
		transfers := c.parseTokenTransfer(tx, account, tokenMints[0], sigInfo.Signature.String(), slot)
		for _, transfer := range transfers {
			select {
			case transferChan <- transfer:
			case <-c.ctx.Done():
				return
			default:
				c.logger.Warn("Transfer channel full, dropping event", "signature", transfer.Signature)
			}
		}
	}
}

func fetchInnerInstructions(tx *rpc.GetTransactionResult) []rpc.InnerInstruction {
	innerInstructions := make([]rpc.InnerInstruction, 0, len(tx.Meta.InnerInstructions))

	for _, pbInner := range tx.Meta.InnerInstructions {
		inner := rpc.InnerInstruction{
			Index:        uint16(pbInner.Index),
			Instructions: make([]solana.CompiledInstruction, 0, len(pbInner.Instructions)),
		}

		for _, pbInstr := range pbInner.Instructions {
			accs := make([]uint16, 0, len(pbInstr.Accounts))
			for _, acc := range pbInstr.Accounts {
				accs = append(accs, uint16(acc))
			}
			inner.Instructions = append(
				inner.Instructions,
				solana.CompiledInstruction{
					ProgramIDIndex: uint16(pbInstr.ProgramIDIndex),
					Accounts:       accs,
					Data:           pbInstr.Data,
				},
			)
		}
		innerInstructions = append(innerInstructions, inner)
	}

	return innerInstructions
}

// parseTokenTransfers extracts token transfer events from a transaction
func (c *SolanaRPCClient) parseTokenTransfer(tx *rpc.GetTransactionResult, targetAccount solana.PublicKey, tokenMint string, signature string, slot uint64) []*models.TokenTransferEvent {
	if tx.Meta == nil {
		log.Println("ERROR transaction meta is empty")
		return nil
	}

	if tx.Meta.Err != nil {
		log.Println("ERROR transaction meta has errors:", tx.Meta.Err)
		return nil
	}

	if tx.Transaction == nil {
		log.Println("ERROR transaction is empty or have errors")
		return nil
	}

	txx, err := tx.Transaction.GetTransaction()
	if err != nil {
		log.Println("ERROR transaction could not be parsed", err)
		return nil
	}

	internalTx := models.Tx{
		Slot:              tx.Slot,
		Transaction:       txx,
		InnerInstructions: fetchInnerInstructions(tx),
	}

	internalTx.FlatInstructions()

	tokenTransfers := make([]*models.TokenTransferEvent, 0)

	for _, instr := range txx.Message.Instructions {
		programID := txx.Message.AccountKeys[instr.ProgramIDIndex]
		if !programID.IsAnyOf(Token22Program, TokenProgram, ATokenProgram) {
			continue
		}

		tpi := osolana.TokenProgramInstruction{}
		err := tpi.Unpack(instr.Data)
		if err != nil {
			log.Println("ERROR could not unpack instruction data", err)
			return nil
		}

		if !tpi.IsTransfer() {
			log.Println("INFO not a token transfer related instruction", err)
			continue
		}

		if err := tpi.ParseAccs(txx, &instr); err != nil {
			log.Println("ERROR could not parse instruction accounts", err)
			return nil
		}

		mintStr := tpi.Mint.String()

		if mintStr == "" {
			continue
		}

		if mintStr != tokenMint {
			continue
		}

		// check sender account
		tokenTransfers = append(tokenTransfers, &models.TokenTransferEvent{
			Signature: signature,
			Slot:      tx.Slot,
			From:      tpi.Owner.String(),
			To:        tpi.Receiver.String(),
			Amount:    tpi.Amount,
			Decimals:  tpi.Decimals,
			TokenMint: tpi.Mint.String(),
		})
	}

	return tokenTransfers
}

// // GetTokenAccountsForOwner gets all token accounts for a given owner and mint
// func (c *SolanaRPCClient) GetTokenAccountsForOwner(owner, mint string) ([]string, error) {
// 	ownerPubkey, err := solana.PublicKeyFromBase58(owner)
// 	if err != nil {
// 		return nil, fmt.Errorf("invalid owner address: %w", err)
// 	}

// 	var result *rpc.GetTokenAccountsByOwnerResult

// 	if mint != "" {
// 		mintPubkey, err := solana.PublicKeyFromBase58(mint)
// 		if err != nil {
// 			return nil, fmt.Errorf("invalid mint address: %w", err)
// 		}

// 		result, err = c.rpcClient.GetTokenAccountsByOwner(
// 			context.Background(),
// 			ownerPubkey,
// 			&rpc.GetTokenAccountsConfig{
// 				Mint: &mintPubkey,
// 			},
// 			&rpc.GetTokenAccountsOpts{
// 				Commitment: rpc.CommitmentConfirmed,
// 				Encoding:   solana.EncodingBase64,
// 			},
// 		)
// 	} else {
// 		result, err = c.rpcClient.GetTokenAccountsByOwner(
// 			context.Background(),
// 			ownerPubkey,
// 			&rpc.GetTokenAccountsByOwnerFilter{
// 				ProgramId: &TokenProgramID,
// 			},
// 			&rpc.GetTokenAccountsByOwnerOpts{
// 				Commitment: rpc.CommitmentConfirmed,
// 				Encoding:   solana.EncodingBase64,
// 			},
// 		)
// 	}

// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get token accounts: %w", err)
// 	}

// 	var accounts []string
// 	for _, account := range result.Value {
// 		accounts = append(accounts, account.Pubkey.String())
// 	}

// 	return accounts, nil
// }

// ListenToTokenAccountTransfers listens for transfers on specific token accounts
func (c *SolanaRPCClient) ListenToTokenAccountTransfers(tokenAccounts []string, tokenMint string) (<-chan *models.TokenTransferEvent, error) {
	transferChan := make(chan *models.TokenTransferEvent, 100)

	// Subscribe to each token account
	for _, accountStr := range tokenAccounts {
		account, err := solana.PublicKeyFromBase58(accountStr)
		if err != nil {
			return nil, fmt.Errorf("invalid token account address %s: %w", accountStr, err)
		}

		go c.listenForTokenTransfers(account, []string{tokenMint}, transferChan)
	}

	return transferChan, nil
}

// // GetUSDTAccountsForOwner is a convenience method to get USDT token accounts for an owner
// func (c *SolanaRPCClient) GetUSDTAccountsForOwner(owner string) ([]string, error) {
// 	return c.GetTokenAccountsForOwner(owner, USDTMintAddress)
// }

// ListenToAllUSDTReceives listens for USDT receives across all token accounts owned by an address
// func (c *SolanaRPCClient) ListenToAllUSDTReceives(ownerAddress string) (<-chan *models.TokenTransferEvent, error) {
// 	// First get all USDT token accounts for the owner
// 	tokenAccounts, err := c.GetUSDTAccountsForOwner(ownerAddress)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get USDT accounts: %w", err)
// 	}

// 	if len(tokenAccounts) == 0 {
// 		c.logger.Warn("No USDT token accounts found for owner", "owner", ownerAddress)
// 		// Return an empty channel that closes immediately
// 		transferChan := make(chan *models.TokenTransferEvent)
// 		close(transferChan)
// 		return transferChan, nil
// 	}

// 	c.logger.Info("Found USDT token accounts", "owner", ownerAddress, "accounts", tokenAccounts)

// 	// Listen to transfers on all found token accounts
// 	return c.ListenToTokenAccountTransfers(tokenAccounts, USDTMintAddress)
// }
