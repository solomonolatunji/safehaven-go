package main

import (
	"context"
	"fmt"

	"github.com/solomonolatunji/safehaven-go"
)

func main() {
	mock := safehaven.NewMockClient()
	mock.RegisterAccount("0123456789", "Ada Lovelace")
	enquiry, err := mock.NameEnquiry(context.Background(), "090286", "0123456789")
	if err != nil {
		panic(err)
	}
	fmt.Println(enquiry.AccountName, safehaven.MockOTP)
}
