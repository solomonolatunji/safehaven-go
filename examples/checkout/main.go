package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	tx, err := client.Checkout.VerifyTransaction(context.Background(), "61e985180e69308aa37a7a94")
	if err != nil {
		panic(err)
	}
	fmt.Println(tx)
}
