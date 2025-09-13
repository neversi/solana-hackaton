package solana

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

type Unpacker interface {
	Name() string
	Unpack(src []byte) error
}

type CachedAccountData struct {
	acc  solana.PublicKey
	data *rpc.DataBytesOrJSON
}

func (ca *CachedAccountData) Key() string {
	return ca.acc.String()
}

func (ca *CachedAccountData) Namespace() string {
	return "solana:account"
}

func (ca *CachedAccountData) Pack() ([]byte, error) {
	return ca.data.GetBinary(), nil
}

func (ca *CachedAccountData) Unpack(src []byte) error {
	ca.data = rpc.DataBytesOrJSONFromBytes(src)
	return nil
}

func (sc *SolanaClient) GetAccountData(
	ctx context.Context,
	acc solana.PublicKey,
	opts *rpc.GetAccountInfoOpts,
) (*rpc.DataBytesOrJSON, error) {
	var res CachedAccountData
	var err error
	if sc.accountCache != nil {
		res.acc = acc
		ok, err := sc.accountCache.GetObject(ctx, &res)
		if err != nil {
			sc.logger.Error("could not get account from cache", "object", res.Key(), "err", err)
		}

		if ok {
			return res.data, nil
		}
	}

	out, err := sc.rcli.GetAccountInfoWithOpts(
		ctx,
		acc,
		opts,
	)
	if err != nil {
		return nil, err
	}

	if sc.accountCache != nil {
		if out == nil {
			res.data = new(rpc.DataBytesOrJSON)
		} else {
			res.data = out.Value.Data
		}
		res.acc = acc

		_, err := sc.accountCache.SaveObject(ctx, &res)
		if err != nil {
			sc.logger.Error("could not save account into cache", "object", res.Key(), "err", err)
		}
	}

	if out == nil {
		return new(rpc.DataBytesOrJSON), nil
	}
	return out.Value.Data, nil
}

func (sc *SolanaClient) GetMultipleAccountsDataFromCache(
	ctx context.Context,
	accs map[solana.PublicKey]Unpacker,
) (map[solana.PublicKey]Unpacker, error) {
	toFound := map[solana.PublicKey]Unpacker{}

	cachedAccounts := map[string]int{}
	fetchedAccounts := map[string]int{}
	totalAccounts := map[string]int{}
	for acc, up := range accs {
		totalAccounts[up.Name()]++
		if sc.accountCache != nil {
			res := CachedAccountData{
				acc: acc,
			}
			ok, err := sc.accountCache.GetObject(ctx, &res)
			if err != nil {
				sc.logger.Error("could not get account from cache", "object", res.Key(), "err", err)
			}

			if ok {
				cachedAccounts[up.Name()]++

				if len(res.data.GetBinary()) == 0 {
					continue
				}
				v := accs[acc]
				if err := v.Unpack(res.data.GetBinary()); err != nil {
					slog.Error("error unpacking", "err", fmt.Errorf("unpacking account %s [%s]: %w", acc.String(), v.Name(), err))
					continue
					// return nil, err
				}

				continue
			}
		}

		fetchedAccounts[up.Name()]++
		toFound[acc] = up
	}

	for accType, count := range totalAccounts {
		sc.metrics.TotalRequestedAccounts.WithLabelValues(accType).Add(float64(count))
		sc.metrics.TotalCachedAccounts.WithLabelValues(accType).Add(float64(cachedAccounts[accType]))
		sc.metrics.TotalFetchedAccounts.WithLabelValues(accType).Add(float64(fetchedAccounts[accType]))

		sc.metrics.ObjectsPerRequest.WithLabelValues(accType, string(CacheServe)).Observe(float64(cachedAccounts[accType]))
		sc.metrics.ObjectsPerRequest.WithLabelValues(accType, string(FetchServe)).Observe(float64(fetchedAccounts[accType]))
	}

	return toFound, nil
}

// TODO Сделать батч кеш имплементацию
func (sc *SolanaClient) GetMultipleAccountsDataRaw(
	ctx context.Context,
	accs map[solana.PublicKey]*rpc.DataBytesOrJSON,
	opts *rpc.GetMultipleAccountsOpts,
) error {
	var err error

	toFound := []solana.PublicKey{}

	for acc := range accs {
		toFound = append(toFound, acc)
	}

	if len(toFound) == 0 {
		return nil
	}

retry:
	out, err := sc.rcli.GetMultipleAccountsWithOpts(
		ctx,
		toFound,
		opts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return err
	}

	toSave := []CachedAccountData{}

	for idx, data := range out.Value {
		if data == nil {
			toSave = append(toSave, CachedAccountData{
				acc:  toFound[idx],
				data: new(rpc.DataBytesOrJSON),
			})
		} else {
			cached := CachedAccountData{
				acc:  toFound[idx],
				data: data.Data,
			}
			accs[cached.acc] = data.Data
			toSave = append(toSave, cached)
		}
	}

	if sc.accountCache != nil {
		for _, data := range toSave {
			_, err := sc.accountCache.SaveObject(ctx, &data)
			if err != nil {
				sc.logger.Error("could not save account into cache", "object", data.Key(), "err", err)
			}
		}
	}

	return nil
}

// TODO Сделать батч кеш имплементацию
func (sc *SolanaClient) GetMultipleAccountsData(
	ctx context.Context,
	accs map[solana.PublicKey][]Unpacker,
	opts *rpc.GetMultipleAccountsOpts,
) error {
	var err error

	toFound := []solana.PublicKey{}

	for acc := range accs {
		toFound = append(toFound, acc)
	}

	if len(toFound) == 0 {
		return nil
	}

retry:
	out, err := sc.rcli.GetMultipleAccountsWithOpts(
		ctx,
		toFound,
		opts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return err
	}

	toSave := []CachedAccountData{}

	for idx, data := range out.Value {
		if data == nil {
			toSave = append(toSave, CachedAccountData{
				acc:  toFound[idx],
				data: new(rpc.DataBytesOrJSON),
			})
		} else {
			cached := CachedAccountData{
				acc:  toFound[idx],
				data: data.Data,
			}
			vs := accs[cached.acc]
			for _, v := range vs {
				if err := v.Unpack(cached.data.GetBinary()); err != nil {
					slog.Error("error unpacking", "err", fmt.Errorf("unpacking account %s [%s]: %w", cached.acc.String(), v.Name(), err))
					continue
				}
			}
			toSave = append(toSave, cached)
		}
	}

	if sc.accountCache != nil {
		for _, data := range toSave {
			_, err := sc.accountCache.SaveObject(ctx, &data)
			if err != nil {
				sc.logger.Error("could not save account into cache", "object", data.Key(), "err", err)
			}
		}
	}

	return nil
}

func (sc *SolanaClient) GetMintAccount(ctx context.Context, acc solana.PublicKey) (*MintAccountData, error) {
	data, err := sc.GetAccountData(
		ctx,
		acc,
		&rpc.GetAccountInfoOpts{
			Encoding:   solana.EncodingBase64,
			Commitment: rpc.CommitmentFinalized,
		},
	)
	if err != nil {
		return nil, err
	}

	ma := MintAccountData{}
	body := data.GetBinary()
	if len(body) == 0 {
		return nil, nil
	}

	if err := ma.Unpack(body); err != nil {
		return nil, err
	}

	return &ma, nil
}

type TokenAccountData struct {
	Mint           solana.PublicKey
	Owner          solana.PublicKey
	Amount         uint64
	Delegate       *solana.PublicKey
	State          uint8
	IsNative       *uint64
	DelegateAmount uint64
	CloseAuthority *solana.PublicKey
}

func (ta *TokenAccountData) Name() string {
	return "token_account"
}

func (ta *TokenAccountData) Unpack(src []byte) error {
	reader := bytes.NewReader(src)
	n, err := reader.Read(ta.Mint[:])
	if err != nil {
		return err
	}

	if n != len(ta.Mint) {
		return fmt.Errorf("could not read mint address")
	}

	n, err = reader.Read(ta.Owner[:])
	if err != nil {
		return err
	}

	if n != len(ta.Owner) {
		return fmt.Errorf("could not read owner address")
	}

	if err := binary.Read(reader, binary.LittleEndian, &ta.Amount); err != nil {
		return err
	}

	var optStr [36]byte

	n, err = reader.Read(optStr[:])
	if err != nil {
		return err
	}

	if n != len(optStr) {
		return fmt.Errorf("could not read delegate")
	}

	if optStr[0] == 0b1 {
		ta.Delegate = new(solana.PublicKey)
		*ta.Delegate = solana.PublicKeyFromBytes(optStr[4:])
	}

	if err := binary.Read(reader, binary.LittleEndian, &ta.State); err != nil {
		return err
	}

	var optU64 [12]byte

	n, err = reader.Read(optU64[:])
	if err != nil {
		return err
	}

	if n != len(optU64) {
		return fmt.Errorf("could not read is native")
	}

	if optU64[0] == 0b1 {
		ta.IsNative = new(uint64)
		// TODO optimize?
		if err := binary.Read(bytes.NewReader(optU64[4:]), binary.LittleEndian, ta.IsNative); err != nil {
			return err
		}
	}

	if err := binary.Read(reader, binary.LittleEndian, &ta.DelegateAmount); err != nil {
		return err
	}

	n, err = reader.Read(optStr[:])
	if err != nil {
		return err
	}

	if n != len(optStr) {
		return fmt.Errorf("could not read clouse authority")
	}

	if optStr[0] == 0b1 {
		ta.CloseAuthority = new(solana.PublicKey)
		*ta.CloseAuthority = solana.PublicKeyFromBytes(optStr[4:])
	}

	return nil
}

func (sc *SolanaClient) GetTokenAccount(ctx context.Context, acc solana.PublicKey) (*TokenAccountData, error) {
retry:
	data, err := sc.GetAccountData(
		ctx,
		acc,
		&rpc.GetAccountInfoOpts{
			Encoding:   solana.EncodingBase64,
			Commitment: rpc.CommitmentFinalized,
		},
	)
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, err
	}

	ta := TokenAccountData{}
	body := data.GetBinary()
	if len(body) == 0 {
		return nil, nil
	}

	if err := ta.Unpack(body); err != nil {
		return nil, err
	}

	return &ta, nil
}
