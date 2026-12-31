package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/interfaces"
)

func main() {
	client := safehaven.NewClientFromEnv()
	va, err := client.Virtual.CreateAccount(context.Background(), interfaces.VirtualAccountRequest{
		AccountName:   "Order #1024",
		Amount:        5000,
		AmountControl: enums.AmountControlFixed,
		ValidFor:      900,
		CallbackURL:   "https://example.com/webhooks/safehaven",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(va.AccountNumber)
}
