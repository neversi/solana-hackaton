package ethereum

import (
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type TransferEvent struct {
	From         common.Address
	To           common.Address
	Value        *big.Int
	TokenAddress common.Address
}

// all transfers
func parseTransferEvents(receipt *types.Receipt) ([]TransferEvent, error) {
	var transfers []TransferEvent
	for _, vLog := range receipt.Logs {

		if len(vLog.Topics) > 0 && vLog.Topics[0] == erc20ABI.Events["Transfer"].ID {
			var transferEvent TransferEvent
			err := erc20ABI.UnpackIntoInterface(&transferEvent, "Transfer", vLog.Data)
			if err != nil {
				log.Fatalln(err.Error())
			}
			transferEvent.From = common.HexToAddress(vLog.Topics[1].Hex())
			transferEvent.To = common.HexToAddress(vLog.Topics[2].Hex())
			transferEvent.TokenAddress = vLog.Address

			transfers = append(transfers, transferEvent)
		}
	}

	return transfers, nil
}

// net transfers
func computeNetTransfers(transfers []TransferEvent) map[string]map[common.Address]*big.Int {
	netTransfers := make(map[string]map[common.Address]*big.Int)

	for _, transfer := range transfers {
		tokenAddr := transfer.TokenAddress.Hex()

		if _, exists := netTransfers[tokenAddr]; !exists {
			netTransfers[tokenAddr] = make(map[common.Address]*big.Int)
		}

		// decrise amount sender
		if _, exists := netTransfers[tokenAddr][transfer.From]; !exists {
			netTransfers[tokenAddr][transfer.From] = big.NewInt(0)
		}
		netTransfers[tokenAddr][transfer.From].Sub(netTransfers[tokenAddr][transfer.From], transfer.Value)

		// add amount receiver
		if _, exists := netTransfers[tokenAddr][transfer.To]; !exists {
			netTransfers[tokenAddr][transfer.To] = big.NewInt(0)
		}
		netTransfers[tokenAddr][transfer.To].Add(netTransfers[tokenAddr][transfer.To], transfer.Value)
	}

	return netTransfers
}
