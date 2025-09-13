package worker_pool

import (
	"fmt"
	"strconv"
	"time"

	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

const baseCandleBarsURL = "https://www.gmgn.cc/defi/quotation/v1/tokens/kline/sol/"

var validResolutions = []string{
	"1m", "5m", "1h", "4h", "1d",
}

func convertCandleBarsURL(t *pb.CandlesRequest) (string, error) {
	if t.Token == "" {
		return "", fmt.Errorf("token cannot be empty")
	}
	if t.Resolution == "" {
		return "", fmt.Errorf("resolution cannot be empty")
	}

	from, to, err := calculateFromAndTo(t.Samplecount, t.Resolution)
	if err != nil {
		return "", fmt.Errorf("calculate from and to: %w", err)
	}
	if from == "" || to == "" {
		return "", fmt.Errorf("from and to values cannot be empty")
	}

	pageURL := baseCandleBarsURL + t.Token + "?resolution=" + t.Resolution + "&from=" + from + "&to=" + to

	return pageURL, nil
}

func calculateFromAndTo(samplecount int32, resolution string) (string, string, error) {
	if samplecount <= 0 {
		return "", "", fmt.Errorf("samplecount must be greater than 0")
	}

	// Default value, should be replaced with actual logic
	to := time.Now().Unix() // Default value, should be replaced with actual logic
	res, err := convertResolution(resolution)
	if err != nil {
		return "", "", fmt.Errorf("invalid resolution: %w", err)
	}
	from := to - int64(samplecount)*res

	return strconv.Itoa(int(from)), strconv.Itoa(int(to)), nil
}

func convertResolution(resolution string) (int64, error) {
	switch resolution {
	case "1m":
		return 60, nil // 1 minute in seconds
	case "5m":
		return 300, nil // 5 minutes in seconds
	case "1h":
		return 3600, nil // 1 hour in seconds
	case "4h":
		return 14400, nil // 4 hours in seconds
	case "1d":
		return 86400, nil // 1 day in seconds
	default:
		return 0, fmt.Errorf("invalid resolution: %s, must be one of: %v", resolution, validResolutions)
	}
}
