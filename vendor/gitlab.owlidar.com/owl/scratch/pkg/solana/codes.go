package solana

import (
	"errors"

	"github.com/gagliardetto/solana-go/rpc/jsonrpc"
)

type Code int

// https://www.quicknode.com/docs/solana/error-references
const (
	BlockNotAvailable = -32004 // because of timeout - retry
	BlockMissing      = -32007 // block never existed - skip

	// https://support.quicknode.com/hc/en-us/articles/5793700679441-Why-are-slots-blocks-missing-on-Solana?_gl=1%2A1ht91nn%2A_gcl_aw%2AR0NMLjE3NDMxOTg1NzYuQ2p3S0NBaUE4THU5QmhBOEVpd0FhZzE2Yi1GbllrSzF2S1hIbVQ3b1RRYWR1dXRuTW1udERidFMwellHS2RVZVM3TW1zMGJRR21OM2ZSb0NKT2dRQXZEX0J3RQ..%2A_gcl_au%2AMTkzNjcxMjQ5Mi4xNzM5NTY4MDA5%2A_ga%2AMTI1NzgxOS4xNzM5OTgyNDk2%2A_ga_DYE4XLEMH3%2AMTc0MzIwMjI0My43Mi4xLjE3NDMyMDI5MTQuNjAuMC4w
	// TODO - implement check mechanism
	BlockSkipped = -32009 // maybe missed in rpc node - for now - skip

	BlockNotYetAvailable = -32014 // not sync or in the pending state - retry
)

func RetrieveCodeFromError(err error) (Code, bool) {
	var rpcError *jsonrpc.RPCError
	if errors.As(err, &rpcError) {
		return Code(rpcError.Code), true
	}

	return 0, false
}
