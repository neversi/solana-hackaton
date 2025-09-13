package validation

import (
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/ethereum/go-ethereum/common"

	"golang.org/x/crypto/sha3"
)

func ValidEthereumAddress(address string) bool {
	re := regexp.MustCompile("^0x[0-9a-fA-F]{40}$")
	if !re.MatchString(address) {
		return false
	}

	if address != strings.ToLower(address) && address != strings.ToUpper(address) {
		return common.IsHexAddress(address) && common.HexToAddress(address).Hex() == address
	}

	return true
}

func ChecksumAddress(address string) string {
	address = strings.ToLower(strings.TrimPrefix(address, "0x"))
	hash := sha3.NewLegacyKeccak256()
	hash.Write([]byte(address))
	hashSum := hex.EncodeToString(hash.Sum(nil))

	var checksumAddr strings.Builder
	checksumAddr.WriteString("0x")

	for i, char := range address {
		if hashSum[i] >= '8' {
			checksumAddr.WriteRune(rune(strings.ToUpper(string(char))[0]))
		} else {
			checksumAddr.WriteRune(char)
		}
	}

	return checksumAddr.String()
}
