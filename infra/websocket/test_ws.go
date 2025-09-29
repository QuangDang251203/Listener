package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ws := "wss://eth-sepolia.g.alchemy.com/v2/sYa4ZgUPdlgTQ9ywY_ds3" // từ .env
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := ethclient.DialContext(ctx, ws)
	if err != nil {
		log.Fatalf("dial ws: %v", err)
	}
	defer c.Close()

	head, err := c.BlockNumber(ctx)
	if err != nil {
		log.Fatalf("blocknum: %v", err)
	}
	fmt.Println("Current head:", head)
}
