package solana

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

// TODO also consider implementing basic token-metadata (optional) (https://github.com/solana-program/token-metadata)
// https://github.com/metaplex-foundation/mpl-token-metadata/blob/23aee718e723578ee5df411f045184e0ac9a9e63/programs/token-metadata/program/src/state/metadata.rs#L16
const (
	MetaplexMetadataID   = "metaqbxxUerdq28cj1RbAWkYQm3ybzjb6a8bt518x1s"
	MetaPlexMetadataSeed = "metadata"
	MetadataMaxNameLen   = 32
	MetadataMaxSymbolLen = 10
	MetadataMaxURILen    = 200
)

const (
	MetadataPointerExtension = 18
	TokenMetadataExtension   = 19
)

type MetadataKey uint8

type MetadataTest struct {
	Key uint8
}

type Metadata struct {
	Key             uint8
	UpdateAuthority solana.PublicKey
	Mint            solana.PublicKey
	name            string
	Symbol          string
	URI             string
}

func (m *Metadata) Name() string {
	return "token_metadata"
}

func (m *Metadata) GetName() string {
	return m.name
}

func (m *Metadata) Unpack(src []byte) error {
	borshDec := bin.NewBorshDecoder(src)
	if err := borshDec.Decode(m); err != nil {
		return err
	}

	m.Symbol = strings.Trim(m.Symbol, "\x00")
	m.name = strings.Trim(m.name, "\x00")
	m.URI = strings.Trim(m.URI, "\x00")

	return nil
}

func (sc *SolanaClient) GetTokenMetadataPDA(ctx context.Context, mint solana.PublicKey) (solana.PublicKey, error) {
	metadataProgramID := solana.MustPublicKeyFromBase58(MetaplexMetadataID)

	seed := [][]byte{
		[]byte(MetaPlexMetadataSeed),
		metadataProgramID.Bytes(),
		mint.Bytes(),
	}

	pda, _, err := solana.FindProgramAddress(seed, metadataProgramID)
	if err != nil {
		return solana.PublicKey{}, err
	}

	return pda, nil
}

// TODO https://solana.com/de/developers/courses/token-extensions/token-extensions-metadata
// GetTokenMetadata retrieves token metadata through metaplex protocol
func (sc *SolanaClient) GetTokenMetadata(ctx context.Context, mint solana.PublicKey) (*Metadata, error) {
	metadataProgramID := solana.MustPublicKeyFromBase58(MetaplexMetadataID)

	seed := [][]byte{
		[]byte(MetaPlexMetadataSeed),
		metadataProgramID.Bytes(),
		mint.Bytes(),
	}

	pda, _, err := solana.FindProgramAddress(seed, metadataProgramID)
	if err != nil {
		return nil, err
	}

retry:
	out, err := sc.GetAccountData(ctx, pda, &rpc.GetAccountInfoOpts{
		Encoding:   solana.EncodingBase64,
		Commitment: rpc.CommitmentFinalized,
	})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, err
	}
	var meta Metadata

	if len(out.GetBinary()) == 0 {
		return nil, nil
	}

	if err := meta.Unpack(out.GetBinary()); err != nil {
		return nil, err
	}

	return &meta, nil
}

const MintSize = 82
const AccountSize = 165
const AccountSizeType = 1

type MintAccountData struct {
	Authority       *solana.PublicKey
	Supply          uint64
	Decimals        uint8
	IsInitialized   bool
	FreezeAuthority *solana.PublicKey
	ExtensionData   map[int][]byte
}

func (ma *MintAccountData) Name() string {
	return "mint_account"
}

func (ma *MintAccountData) Unpack(src []byte) error {
	var optStr [36]byte
	var u8 uint8

	reader := bytes.NewReader(src)

	n, err := reader.Read(optStr[:])
	if err != nil {
		return err
	}

	if n != len(optStr) {
		return fmt.Errorf("could not read delegate")
	}

	if optStr[0] == 0b1 {
		ma.Authority = new(solana.PublicKey)
		*ma.Authority = solana.PublicKeyFromBytes(optStr[4:])
	}

	if err := binary.Read(reader, binary.LittleEndian, &ma.Supply); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &ma.Decimals); err != nil {
		return err
	}

	if err := binary.Read(reader, binary.LittleEndian, &u8); err != nil {
		return err
	}

	if u8 == 1 {
		ma.IsInitialized = true
	} else if u8 > 1 {
		return fmt.Errorf("invalid data")
	}

	n, err = reader.Read(optStr[:])
	if err != nil {
		return err
	}

	if n != len(optStr) {
		return fmt.Errorf("could not read delegate")
	}

	if optStr[0] == 0b1 {
		ma.FreezeAuthority = new(solana.PublicKey)
		*ma.FreezeAuthority = solana.PublicKeyFromBytes(optStr[4:])
	}

	if len(src) > AccountSize && src[AccountSize] == AccountSizeType {
		reader = bytes.NewReader(src[AccountSize+AccountSizeType:])
		ma.ExtensionData = make(map[int][]byte)
		for {
			var u16 uint16
			if err := binary.Read(reader, binary.LittleEndian, &u16); err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			extensionType := u16

			if err := binary.Read(reader, binary.LittleEndian, &u16); err != nil {
				return err
			}
			extensionDataLen := u16

			data := make([]byte, extensionDataLen)
			n, err := reader.Read(data)
			if err != nil {
				return err
			}

			if n != len(data) {
				return fmt.Errorf("could not read extension data for type: %v", extensionType)
			}

			ma.ExtensionData[int(extensionType)] = data
		}
	}

	return nil
}

type MetadataPointer struct {
	Authority       *solana.PublicKey
	MetadataAddress *solana.PublicKey
}

type TokenExtensionMetadata struct {
	UpdateAuthority    *solana.PublicKey
	Mint               solana.PublicKey
	Name               string
	Symbol             string
	URI                string
	AdditionalMetadata []struct {
		Key   string
		Value string
	}
}

func (ma *MintAccountData) GetMetadataPointer() (*MetadataPointer, error) {
	if ma.ExtensionData == nil {
		return nil, nil
	}

	data, ok := ma.ExtensionData[MetadataPointerExtension]
	if !ok {
		return nil, nil
	}

	// Optional<>
	// var optStr [1]byte
	var str [32]byte
	var mp MetadataPointer

	reader := bytes.NewReader(data)

	// n, err := reader.Read(optStr[:])
	// if err != nil {
	// 	return nil, err
	// }

	// if n != len(optStr) {
	// 	return nil, fmt.Errorf("could not read opt flag")
	// }

	// if optStr[0] == 0b1 {
	n, err := reader.Read(str[:])
	if err != nil {
		return nil, err
	}
	if n != len(str) {
		return nil, fmt.Errorf("could not read authority")
	}

	mp.Authority = new(solana.PublicKey)
	*mp.Authority = solana.PublicKeyFromBytes(str[:])
	// }

	// n, err = reader.Read(optStr[:])
	// if err != nil {
	// 	return nil, err
	// }

	// if n != len(optStr) {
	// 	return nil, fmt.Errorf("could not read opt flag")
	// }

	// if optStr[0] == 0b1 {
	n, err = reader.Read(str[:])
	if err != nil {
		return nil, err
	}
	if n != len(str) {
		return nil, fmt.Errorf("could not read metadata address")
	}

	mp.MetadataAddress = new(solana.PublicKey)
	*mp.MetadataAddress = solana.PublicKeyFromBytes(str[:])
	// }

	return &mp, nil
}

func (ma *MintAccountData) GetTokenExtensionMetadata() (*TokenExtensionMetadata, error) {
	if ma.ExtensionData == nil {
		return nil, nil
	}

	data, ok := ma.ExtensionData[TokenMetadataExtension]
	if !ok {
		return nil, nil
	}

	m := TokenExtensionMetadata{}

	borshDec := bin.NewBorshDecoder(data)
	if err := borshDec.Decode(&m); err != nil {
		return nil, err
	}

	m.Symbol = strings.Trim(m.Symbol, "\x00")
	m.Name = strings.Trim(m.Name, "\x00")
	m.URI = strings.Trim(m.URI, "\x00")

	return &m, nil
}
