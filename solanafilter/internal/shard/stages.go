package shard

import (
	"context"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/internal/model"
	osolana "gitlab.owlidar.com/owl/scratch/pkg/solana"
)

type Job struct {
	acceptedTime  time.Time
	Tx            *model.Tx
	Accs          map[string]map[solana.PublicKey]osolana.Unpacker
	TokenAccsInfo *model.TokenAccsInfo
	Res           any
	Err           error
	Skip          map[string]struct{}
}

type Stager struct {
	Stage func(ctx context.Context, req *Job, sendCh chan<- *Job)
	Name  string
}

type Stages []Stager
