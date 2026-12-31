package main

import (
	"fmt"

	"github.com/viardex/safehaven-go"
)

func main() {
	raw := []byte(`{"eventType":"account.credit","type":"transfer","data":{"amount":5000}}`)
	ev, err := safehaven.ParseWebhookEvent(raw)
	if err != nil {
		panic(err)
	}
	fmt.Println(ev.Kind, ev.Data)
}
