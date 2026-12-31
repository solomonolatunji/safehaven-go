package safehavenlaravel

import (
	"testing"

	"github.com/solomonolatunji/safehaven-go"
)

func TestNewDefaults(t *testing.T) {
	client := safehaven.NewClient(safehaven.Config{
		ClientID:        "client-1",
		CompanyURL:      "https://viardex.com",
		ClientAssertion: "test-assertion",
	})
	pkg := New(Options{Client: client})
	if pkg.Client() != client {
		t.Fatal("expected package to preserve supplied client")
	}
	if pkg.opts.WebhookPath != "/webhooks/safehaven" {
		t.Fatalf("unexpected webhook path: %s", pkg.opts.WebhookPath)
	}
	if pkg.opts.SignatureHeader != "X-SafeHaven-Signature" {
		t.Fatalf("unexpected signature header: %s", pkg.opts.SignatureHeader)
	}
}
