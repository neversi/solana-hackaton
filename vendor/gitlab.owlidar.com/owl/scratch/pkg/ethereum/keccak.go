package ethereum

import (
	"fmt"

	"golang.org/x/crypto/sha3"
)

const (
	Keccak256ERC20TransferHash = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
	TransferSelector           = "0xa9059cbb"
)

// Keccak256Hash calculate hash for ERC methods
// example: Transfer(address,uint256) -> 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef
func Keccak256Hash(input string) string {
	hash := sha3.NewLegacyKeccak256()
	hash.Write([]byte(input))
	return fmt.Sprintf("0x%x", hash.Sum(nil))
}
