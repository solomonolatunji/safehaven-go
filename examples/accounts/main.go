package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	res, err := client.Account.GetAccounts(context.Background(), 0, 20, false)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Accounts: %d (total=%d)\n", len(res.Data), res.Pagination.Total)
}
