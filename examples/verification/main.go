package main

import (
	"context"
	"fmt"

	"github.com/viardex/safehaven-go"
	"github.com/viardex/safehaven-go/enums"
)

func main() {
	client := safehaven.NewClientFromEnv()
	res, err := client.Verification.InitiateVerification(context.Background(), enums.IdentityBVN, "12345678901", "", false)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.IdentityID, res.Message)
}
