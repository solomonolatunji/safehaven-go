package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	banks, err := client.USSD.GetBanks(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("USSD banks: %d\n", len(banks))
}
