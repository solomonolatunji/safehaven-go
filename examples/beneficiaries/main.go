package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	client := safehaven.NewClientFromEnv()
	list, err := client.Beneficiary.GetBeneficiaries(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("Beneficiaries: %d\n", len(list))
}
