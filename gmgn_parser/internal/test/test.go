package main

import (
	"fmt"
	"os/exec"
	"sync"
	"time"
)

func main() {
	numWorkers := 8
	jobs := make(chan int, 10)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for range jobs {
				start := time.Now()
				fmt.Printf("[Worker %d] Starting request\n", workerID)
				runGrpcurlSwaps(workerID)
				fmt.Printf("[Worker %d] Done in %v\n", workerID, time.Since(start))
			}
		}(i)
	}
	time.Sleep(2 * time.Second)
	for range 10 {
		jobs <- 1
	}
	close(jobs)

	wg.Wait()
}

func runGrpcurlTraders(workerID int) {
	fullPayload := fmt.Sprintf(`{"token":"Ht9hwD6z3HEmMV446bD895s1n7oJNdyupPud4U9Apump"}`)

	cmd := exec.Command("grpcurl", "-plaintext", "-d", fullPayload, "0.0.0.0:9049", "gmgn_parser.ParsingService/ParseTraders")

	_, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[Worker %d] Error: %v\n", workerID, err)
	}
	// fmt.Printf("[Worker %d] Output:\n%s\n", workerID, output)
}

func runGrpcurlWallets(workerID int) {
	cmd := exec.Command("grpcurl", "-plaintext", "-d", `{
		"period": "5m",
		"orderby": "pnl_1d",
		"direction": "desc",
		"tag": ["snipe_bot", "smart_degen"],
		"add_filters": {
			"winrate_7d_range": {
				"min": 0.5,
				"max": 1.0
			},
			"txs_7d_range": {
				"min": 10,
				"max": 1000
			},
			"avg_cost_7d_range": {
				"min": 200,
				"max": 20000
			}
		}
	}`, "0.0.0.0:9049", "gmgn_parser.ParsingService/ParseWallets")

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[Worker %d] Error: %v\n", workerID, err)
		fmt.Printf("[Worker %d] Full Output:\n%s\n", workerID, output)
	} else {
		fmt.Printf("[Worker %d] Success:\n%s\n", workerID, output)
	}
}

func runGrpcurlSwaps(workerID int) {
	cmd := exec.Command("grpcurl", "-plaintext", "-d", `{
		"period": "1m",
		"orderby": "liquidity",
		"direction": "desc",
		"platforms": ["pump", "raydium"],
		"filters": ["burn"],
		"add_filters": {
			"created_range": {
				"min": "5m",
				"max": "1h"
			},
			"liquidity_range": {
				"min": 10000,
				"max": 500000
			},
			"marketcap_range": {
				"min": 50000
			},
			"volume_range": {
				"min": 1000
			}
		}
	}`, "localhost:9049", "gmgn_parser.ParsingService/ParseSwaps")

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[Worker %d] Error: %v\n", workerID, err)
		fmt.Printf("[Worker %d] Full Output:\n%s\n", workerID, output)
	} else {
		// fmt.Printf("[Worker %d] Success:\n%s\n", workerID, output)
	}
}
