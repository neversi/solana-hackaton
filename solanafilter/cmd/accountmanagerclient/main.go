package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"

	"github.com/gagliardetto/solana-go"
	"github.com/neversi/solana-hackaton/solanafilter/pkg/pb/accountmanager"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func generateRandomKey() []byte {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return b
}

func main() {
	conn, err := grpc.NewClient("localhost:9049", grpc.WithTransportCredentials(
		insecure.NewCredentials(),
	))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := accountmanager.NewAccountManagerClient(conn)

	accs := [][]byte{
		solana.MustPublicKeyFromBase58("6p6xgHyF7AeE6TZkSmFsko444wqoP15icUSqi2jfGiPN").Bytes(),
		solana.MustPublicKeyFromBase58("JD1dHSqYkrXvqUVL8s6gzL1yB7kpYymsHfwsGxgwp55h").Bytes(),
		solana.MustPublicKeyFromBase58("585m8Xrg71A8s3JmxdcEgbfyXdAAMDzt9bSMLFBauv6z").Bytes(),
		solana.MustPublicKeyFromBase58("585m8Xrg71A8s3JmxdcEgbfyXdAAMDzt9bSMLFBauv6z").Bytes(),
	}

	resp, err := client.GetMultipleAccountRaw(context.Background(), &accountmanager.GetAccountRequest{
		Accounts: accs,
	})
	if err != nil {
		log.Fatalf("could not process data: %v", err)
	}

	fmt.Println("Response:")
	for k, v := range resp.GetAccountsData() {
		acc := solana.MustPublicKeyFromBase58(k)
		fmt.Printf("Address: %s\nValue: %x\n", acc, v)
	}
}
