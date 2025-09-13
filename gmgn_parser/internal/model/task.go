package model

import (
	pb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
)

type Task struct {
	ID      string
	Payload *pb.TaskPayload
}
