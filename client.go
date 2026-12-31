// Package safehaven provides a hardened, framework-neutral Go SDK for the SafeHaven MFB API.
//
// Private OAuth2 token management and HTTP transport logic live under internal/transport
// following the official Go module layout guide (https://go.dev/doc/modules/layout).
// Laravel Go integration lives in the nested submodule github.com/viardex/safehaven-go/laravel.
package safehaven

import (
	"net/http"
	"time"

	"github.com/viardex/safehaven-go/internal/transport"
	"github.com/viardex/safehaven-go/services"
)

// Client is the top-level SafeHaven SDK entry point exposing all resource services.
type Client struct {
	cfg       Config
	requestor *transport.Requestor

	// Account manages bank accounts, sub-accounts, balances, and statements.
	Account *services.AccountService
	// Virtual manages dynamic virtual accounts and their transfer statuses.
	Virtual *services.VirtualAccountService
	// Transfer manages bank lists, name enquiry, transfers, and transfer status checks.
	Transfer *services.TransferService
	// Beneficiary manages saved transfer beneficiaries.
	Beneficiary *services.BeneficiaryService
	// Billing manages value-added services (airtime, data, cable TV, utilities).
	Billing *services.BillingService
	// Verification manages BVN/NIN OTP identity checks and credit checks.
	Verification *services.VerificationService
	// USSD manages USSD payment banks and payment references.
	USSD *services.UssdPaymentService
	// Checkout verifies SafeHaven Checkout JS transactions.
	Checkout *services.CheckoutService
}

// NewClient constructs a Client using the provided Config and an optional custom *http.Client.
func NewClient(cfg Config, httpClient ...*http.Client) *Client {
	n := cfg.normalized()
	var hc *http.Client
	if len(httpClient) > 0 && httpClient[0] != nil {
		hc = httpClient[0]
	}
	req := transport.NewRequestor(n.toTransportSettings(), hc)
	return &Client{
		cfg:          n,
		requestor:    req,
		Account:      services.NewAccountService(req),
		Virtual:      services.NewVirtualAccountService(req),
		Transfer:     services.NewTransferService(req),
		Beneficiary:  services.NewBeneficiaryService(req),
		Billing:      services.NewBillingService(req),
		Verification: services.NewVerificationService(req),
		USSD:         services.NewUssdPaymentService(req),
		Checkout:     services.NewCheckoutService(req),
	}
}

// NewClientFromEnv constructs a Client populated from SAFE_HAVEN_* environment variables.
func NewClientFromEnv(httpClient ...*http.Client) *Client {
	return NewClient(ConfigFromEnv(), httpClient...)
}

// Config returns a copy of the normalized configuration used by this Client.
func (c *Client) Config() Config { return c.cfg }

// InvalidateToken clears the cached OAuth2 access token so the next call refreshes it.
func (c *Client) InvalidateToken() { c.requestor.InvalidateToken() }

// GenerateClientAssertion creates a signed RS256 JWT client assertion using cfg.AssertionTTL.
func GenerateClientAssertion(cfg Config) (string, error) {
	return GenerateClientAssertionWithTTL(cfg, cfg.AssertionTTL)
}

// GenerateClientAssertionWithTTL creates a signed RS256 JWT client assertion with an explicit TTL.
func GenerateClientAssertionWithTTL(cfg Config, ttl time.Duration) (string, error) {
	return transport.GenerateClientAssertion(cfg.normalized().toTransportSettings(), ttl)
}
