package accountpoller

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

type AccountPoller struct {
	rps          int
	accountLimit int

	ocli  *osolana.SolanaClient
	amCli accountmanager.AccountManagerClient

	requestCh chan AccountPollRequest

	accountsPerRequest prometheus.Histogram
	requestsPerPoll    prometheus.Histogram
}

type AccountPollRequest struct {
	accs     map[solana.PublicKey]osolana.Unpacker
	mustAccs map[solana.PublicKey]osolana.Unpacker
	callback func()
}

func NewAccountPoller(rps, accountLimit int, ocli *osolana.SolanaClient, amCli accountmanager.AccountManagerClient) *AccountPoller {
	return &AccountPoller{
		requestCh:    make(chan AccountPollRequest, 10*accountLimit),
		rps:          rps,
		accountLimit: accountLimit,
		ocli:         ocli,
		amCli:        amCli,
		accountsPerRequest: promauto.NewHistogram(prometheus.HistogramOpts{
			Subsystem: "account_poller",
			Name:      "accounts_per_request",
			Buckets:   prometheus.LinearBuckets(0, 10, 20),
		}),
		requestsPerPoll: promauto.NewHistogram(prometheus.HistogramOpts{
			Subsystem: "account_poller",
			Name:      "requests_per_polling",
			Buckets:   prometheus.LinearBuckets(0, 5, 20),
		}),
	}
}

func (ac *AccountPoller) RequestBlocked(accs, mustAccs map[solana.PublicKey]osolana.Unpacker) {
	done := make(chan struct{})

	ac.requestCh <- AccountPollRequest{
		accs:     accs,
		mustAccs: mustAccs,
		callback: func() {
			close(done)
		},
	}

	<-done
}

func (ac *AccountPoller) Request(
	accs map[solana.PublicKey]osolana.Unpacker,
	mustAccs map[solana.PublicKey]osolana.Unpacker,
	callback func(),
) {
	ac.requestCh <- AccountPollRequest{
		accs:     accs,
		mustAccs: mustAccs,
		callback: callback,
	}
}

func (ac *AccountPoller) Run(ctx context.Context) error {
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	errCh := make(chan error, 1)

	fetchAccounts := func(handleRequests []AccountPollRequest) {
		overallAccs := map[solana.PublicKey][]osolana.Unpacker{}
		for _, req := range handleRequests {
			for acc, unpacker := range req.accs {
				overallAccs[acc] = append(overallAccs[acc], unpacker)
			}
		}

		ac.accountsPerRequest.Observe(float64(len(overallAccs)))
		ac.requestsPerPoll.Observe(float64(len(handleRequests)))

		if len(overallAccs) > ac.accountLimit {
			accsPart := map[solana.PublicKey][]osolana.Unpacker{}
			for acc, u := range overallAccs {
				accsPart[acc] = u

				if len(accsPart) == 100 {
					if err := ac.GetMultipleAccountsData(ctx, accsPart); err != nil {
						slog.Error("error while fetching accounts", "err", err.Error())
						errCh <- err
						return
					}
					accsPart = make(map[solana.PublicKey][]osolana.Unpacker)
				}
			}
		} else {
			if err := ac.GetMultipleAccountsData(ctx, overallAccs); err != nil {
				slog.Error("error while fetching accounts", "err", err.Error())
				errCh <- err
				return
			}
		}

		for _, req := range handleRequests {
			// TODO go func?
			go req.callback()
		}
	}

	accsCount := 0
	requests := make([]AccountPollRequest, 0, ac.accountLimit)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if len(requests) != 0 {
				go fetchAccounts(requests)
				accsCount = 0
				requests = make([]AccountPollRequest, 0, ac.accountLimit)
			}
		case req, ok := <-ac.requestCh:
			if !ok {
				return nil
			}

			toFetch, err := ac.ocli.GetMultipleAccountsDataFromCache(ctx, req.accs)
			if err != nil {
				slog.Error("error while getting accounts from cache", "err", err.Error())
				return err
			}

			for addr, up := range req.mustAccs {
				toFetch[addr] = up
			}

			if len(toFetch) == 0 {
				go req.callback()
				continue
			}

			req.accs = toFetch

			if accsCount+len(req.accs)+len(req.mustAccs) >= ac.accountLimit {
				if len(toFetch) >= 100 {
					go fetchAccounts([]AccountPollRequest{req})
					continue
				}
				go fetchAccounts(requests)
				accsCount = 0
				requests = make([]AccountPollRequest, 0, ac.accountLimit)
			}

			accsCount += len(req.accs)
			requests = append(requests, req)
		case err := <-errCh:
			slog.Error("error while processing account fetching")
			return err
		}
	}
}

func (ac *AccountPoller) GetMultipleAccountsData(ctx context.Context, accs map[solana.PublicKey][]osolana.Unpacker) error {
	toFetchAccs := [][]byte{}
	for acc := range accs {
		toFetchAccs = append(toFetchAccs, acc.Bytes())
	}
	resp, err := ac.amCli.GetMultipleAccountRaw(ctx, &accountmanager.GetAccountRequest{
		Accounts: toFetchAccs,
	})
	if err != nil {
		return err
	}

	for acc, data := range resp.GetAccountsData() {
		vs := accs[solana.MustPublicKeyFromBase58(acc)]
		for _, v := range vs {
			if err := v.Unpack(data); err != nil {
				slog.Error("error unpacking", "err", fmt.Errorf("unpacking account %s [%s]: %w", acc, v.Name(), err))
				continue
			}
		}
	}

	return nil
}
