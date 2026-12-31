package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	banks, err := client.Transfer.GetBanks(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("Loaded %d banks\n", len(banks))
}
