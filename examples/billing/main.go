package main

import (
	"context"
	"fmt"

	"github.com/viardex/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	svcs, err := client.Billing.GetServices(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("VAS services: %d\n", len(svcs))
}
