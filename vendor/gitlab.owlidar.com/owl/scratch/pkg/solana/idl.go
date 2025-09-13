package solana

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

const anchorSeed = "anchor:idl"

type IDLAuthority struct {
	Authority solana.PublicKey
	Length    uint32
}

type IDLMeta struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Spec        string `json:"spec"`
	Description string `json:"description"`
}

type IDLInstruction struct {
	Name          string  `json:"Name"`
	Discriminator [8]byte `json:"discriminator"`
}

type IDLAccount struct {
	Name     string `json:"name"`
	Address  string `json:"address,omitempty"`
	Writable bool   `json:"writable,omitempty"`
	Signer   bool   `json:"signer,omitempty"`
}

type IDLArg struct {
	Name string `json:"name"`
	Type any    `json:"type"`
}

type IDL struct {
	Address      string           `json:"address"`
	Metadata     IDLMeta          `json:"metadata"`
	Instructions []IDLInstruction `json:"instructions"`
}

func (c *SolanaClient) GetProgramIdlJson(ctx context.Context, programId string) ([]byte, error) {
	programPubKey, err := solana.PublicKeyFromBase58(programId)
	if err != nil {
		return nil, fmt.Errorf("invalid input programId: %w", err)
	}

	pk, _, err := solana.FindProgramAddress(nil, programPubKey)
	if err != nil {
		return nil, err
	}

	pk, err = solana.CreateWithSeed(pk, anchorSeed, programPubKey)
	if err != nil {
		return nil, err
	}

retry:
	ai, err := c.rcli.GetAccountInfoWithOpts(ctx, pk, &rpc.GetAccountInfoOpts{
		Encoding: solana.EncodingBase64,
	})
	if err != nil {
		if strings.Contains(err.Error(), "429") {
			time.Sleep(retryInterval)
			goto retry
		}
		return nil, err
	}
	if ai == nil {
		return nil, ErrNoAccountInfo
	}

	body := ai.Value.Data.GetBinary()
	data := body[8:]

	y, err := deserializeIdlAccount(data)
	if err != nil {
		return nil, err
	}

	rawPayload := data[binary.Size(uint32(0))+binary.Size(y.Authority) : binary.Size(uint32(0))+binary.Size(y.Authority)+int(y.Length)]

	zlibReader, err := zlib.NewReader(bytes.NewReader(rawPayload))
	if err != nil {
		return nil, err
	}

	str := bytes.NewBuffer([]byte{})

	if _, err := io.Copy(str, zlibReader); err != nil { //nolint:gosec
		return nil, err
	}

	return str.Bytes(), nil
}

func deserializeIdlAccount(data []byte) (IDLAuthority, error) {
	var s IDLAuthority
	buf := bytes.NewReader(data)
	err := binary.Read(buf, binary.LittleEndian, &s.Authority)
	if err != nil {
		return IDLAuthority{}, err
	}

	err = binary.Read(buf, binary.LittleEndian, &s.Length)
	if err != nil {
		return IDLAuthority{}, err
	}
	return s, nil
}
