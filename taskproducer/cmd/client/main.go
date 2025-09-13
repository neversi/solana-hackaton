package main

import (
	"context"
	"log"

	gmgnpb "github.com/neversi/solana-hackaton/gmgn_parser/pkg/pb/gmgn_parser"
	pb "github.com/neversi/solana-hackaton/taskproducer/pkg/pb/taskproducer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:7000",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		log.Fatal("failed to start")
	}

	client := pb.NewTaskProducerClient(conn)

	d := &gmgnpb.CandlesResponse{
		Code: 200,
		Msg:  "some message",
		Data: &gmgnpb.CandlesListResponse{},
	}

	rawJson, err := proto.Marshal(d)
	if err != nil {
		log.Fatal("failed to marshal, error: ", err)
	}

	resp, err := client.Produce(context.Background(), &pb.ProduceRequest{
		TaskId:   "Temu",
		RawJson:  rawJson,
		RespType: pb.RespType_CandlesResponse,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("OK: ", resp.Ok)
}
