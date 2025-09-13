package worker_pool

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseTokenMcapUrl = "https://gmgn.ai/api/v1/token_mcap_candles/sol/"

var ValidResolutions = map[string]bool{"1m": true, "5m": true, "15m": true, "1h": true, "1d": true}

func convertTokenMcapUrl(m *gmgn_parser.TokenMcapRequest) (string, error) {
	if m.TokenAddress == "" {
		return "", fmt.Errorf("token address cannot be empty")
	}

	if !IsValidSolanaAddress(m.TokenAddress) {
		return "", fmt.Errorf("invalid token_address %s", m.TokenAddress)
	}
	u, err := url.Parse(baseTokenMcapUrl + m.TokenAddress)
	if err != nil {
		return "", err
	}

	q := url.Values{}

	q.Add("resolution", m.Resolution)
	from, to := CalculateFromAndTo(m.Limit, m.Resolution)
	q.Add("from", from)

	q.Add("to", to)
	q.Add("limit", strconv.Itoa(int(m.Limit)))

	deviceID := uuid.New().String()
	q.Add("device_id", deviceID)
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func CalculateFromAndTo(limit int32, resolution string) (string, string) {

	now := time.Now()
	to := now.UnixMilli()

	from := 0

	return fmt.Sprintf("%d", from), fmt.Sprintf("%d", to)
}
