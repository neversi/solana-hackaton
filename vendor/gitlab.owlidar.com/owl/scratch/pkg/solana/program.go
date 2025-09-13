package solana

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
)

var ErrInvalidAddress = errors.New("invalid address")
var ErrNotProgram = errors.New("address is not a program")

type ProgramType uint32

const (
	ProgramExecType ProgramType = 2
	ProgramDataType ProgramType = 3
)

type ProgramMeta struct {
	programType ProgramType
	DataAddress *solana.PublicKey
	Data        *ProgramData
}

// TODO add program data bin if necessary
type ProgramData struct {
	Slot uint64
	_    []byte
}

func (pm *ProgramMeta) Unpack(src []byte) error {
	var u32 uint32
	var u64 uint64

	reader := bytes.NewReader(src)
	if err := binary.Read(reader, binary.LittleEndian, &u32); err != nil {
		return err
	}

	pm.programType = ProgramType(u32)

	switch pm.programType {
	case ProgramDataType:
		if err := binary.Read(reader, binary.LittleEndian, &u64); err != nil {
			return err
		}
		pm.Data = new(ProgramData)
		pm.Data.Slot = u64
	case ProgramExecType:
		var addr [32]byte
		n, err := reader.Read(addr[:])
		if err != nil {
			return err
		}
		if n != 32 {
			return ErrInvalidAddress
		}
		pm.DataAddress = (*solana.PublicKey)(addr[:])
	}

	return nil
}

func (sc *SolanaClient) GetProgramMeta(
	ctx context.Context,
	addr solana.PublicKey,
) (*ProgramMeta, error) {
	out, err := sc.rcli.GetAccountInfoWithOpts(
		ctx,
		addr,
		&rpc.GetAccountInfoOpts{
			Encoding:   solana.EncodingBase64,
			Commitment: rpc.CommitmentFinalized,
		})
	if err != nil {
		return nil, fmt.Errorf("error while getting account %v: %w", addr, err)
	}

	if out.Value.Owner == solana.BPFLoaderProgramID || out.Value.Owner == solana.BPFLoaderDeprecatedProgramID {
		return nil, nil
	} else if out.Value.Owner != solana.BPFLoaderUpgradeableProgramID {
		return nil, ErrNotProgram
	}

	pm := ProgramMeta{}
	if err := pm.Unpack(out.Value.Data.GetBinary()); err != nil {
		return nil, err
	}

	return &pm, nil
}

func (sc *SolanaClient) GetProgramLastUpdateSlot(
	ctx context.Context,
	addr solana.PublicKey,
) (uint64, error) {
	out, err := sc.rcli.GetAccountInfoWithOpts(
		ctx,
		addr,
		&rpc.GetAccountInfoOpts{
			Encoding:   solana.EncodingBase64,
			Commitment: rpc.CommitmentFinalized,
		})
	if err != nil {
		return 0, fmt.Errorf("error while getting account %v: %w", addr, err)
	}

	pm := ProgramMeta{}
	if err := pm.Unpack(out.Value.Data.GetBinary()); err != nil {
		return 0, err
	}

	if pm.programType == ProgramDataType {
		return pm.Data.Slot, nil
	}

	if pm.programType == ProgramExecType {
		out, err := sc.rcli.GetAccountInfoWithOpts(
			ctx,
			*pm.DataAddress,
			&rpc.GetAccountInfoOpts{
				Encoding:   solana.EncodingBase64,
				Commitment: rpc.CommitmentFinalized,
			})
		if err != nil {
			return 0, fmt.Errorf("error while getting data account %v: %w", addr, err)
		}

		dataPM := ProgramMeta{}
		if err := dataPM.Unpack(out.Value.Data.GetBinary()); err != nil {
			return 0, err
		}
		if dataPM.programType == ProgramDataType {
			return dataPM.Data.Slot, nil
		}
	}

	return 0, ErrInvalidAddress
}
