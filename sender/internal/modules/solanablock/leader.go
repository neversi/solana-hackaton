package solanablock

import (
	"log/slog"
	"time"

	"github.com/heyvito/go-leader/leader"
	"gitlab.owlidar.com/owl/scratch/pkg/logger"
)

type Leader struct {
	logger *slog.Logger
	leader.Leader
}

func NewLeaderElection(
	logger logger.Logger,
	cli leader.RedisCompatible,
	key string,
	onPromote func(),
	onDemote func(),
	onError func(err error),
) *Leader {
	procLeader, promoted, demoted, errored := leader.NewLeader(leader.Opts{
		Redis: cli,
		TTL:   10 * time.Second,
		Wait:  5 * time.Second,
		Key:   key,
	})

	l := &Leader{
		Leader: procLeader,
		logger: logger.GetSlogLogger().With("leader-election", key),
	}

	go func() {
		for {
			select {
			case <-promoted:
				l.logger.Info("member promoted")
				onPromote()
			case <-demoted:
				l.logger.Info("member demoted")
				onDemote()
			case err := <-errored:
				l.logger.Error("leader election error", "err", err)
				onError(err)
			}
		}
	}()

	procLeader.Start()

	return l
}
