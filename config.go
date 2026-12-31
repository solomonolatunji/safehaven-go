package safehaven

import (
	"os"
	"strings"
	"time"

	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/transport"
)

func (c Config) toTransportSettings() transport.Settings {
	return transport.Settings{
		BaseURL:                 c.BaseURL,
		ClientID:                c.ClientID,
		CompanyURL:              c.CompanyURL,
		PrivateKey:              c.PrivateKey,
		PrivateKeyPath:          c.PrivateKeyPath,
		ClientAssertion:         c.ClientAssertion,
		SettlementAccountNumber: c.SettlementAccountNumber,
		SettlementAccountID:     c.SettlementAccountID,
		BankCode:                c.BankCode,
		CallbackURL:             c.CallbackURL,
		AssertionTTL:            c.AssertionTTL,
		TokenExpiryBuffer:       c.TokenExpiryBuffer,
		OAuthTimeout:            c.OAuthTimeout,
		RequestTimeout:          c.RequestTimeout,
		MaxRateLimitRetries:     c.MaxRateLimitRetries,
		RetryWait:               c.RetryWait,
		MaxRetryAfterWait:       c.MaxRetryAfterWait,
	}
}

// Default endpoints, bank codes, timeouts, and retry settings for SafeHaven MFB API.
const (
	DefaultSandboxEndpoint    = "https://api.sandbox.safehavenmfb.com"
	DefaultProductionEndpoint = "https://api.safehavenmfb.com"
	DefaultBankCode           = "090286"
	DefaultAssertionTTL       = 5 * time.Minute
	DefaultTokenExpiryBuffer  = 60 * time.Second
	DefaultOAuthTimeout       = 15 * time.Second
	DefaultRequestTimeout     = 30 * time.Second
	DefaultMaxRateLimitRetry  = 2
	DefaultRetryWait          = 100 * time.Millisecond
	DefaultMaxRetryAfterWait  = 2 * time.Second
)

// Config configures a SafeHaven Client. Zero-valued optional fields fall back to safe defaults.
type Config struct {
	Environment             enums.Environment
	BaseURL                 string
	SandboxEndpoint         string
	ProductionEndpoint      string
	ClientID                string
	CompanyURL              string
	PrivateKey              string
	PrivateKeyPath          string
	ClientAssertion         string
	SettlementAccountNumber string
	SettlementAccountID     string
	BankCode                string
	CallbackURL             string
	WebhookSecret           string
	AssertionTTL            time.Duration
	TokenExpiryBuffer       time.Duration
	OAuthTimeout            time.Duration
	RequestTimeout          time.Duration
	MaxRateLimitRetries     int
	RetryWait               time.Duration
	MaxRetryAfterWait       time.Duration
}

func (c Config) normalized() Config {
	out := c
	if out.Environment != enums.EnvironmentProduction {
		out.Environment = enums.EnvironmentSandbox
	}
	if strings.TrimSpace(out.SandboxEndpoint) == "" {
		out.SandboxEndpoint = DefaultSandboxEndpoint
	}
	if strings.TrimSpace(out.ProductionEndpoint) == "" {
		out.ProductionEndpoint = DefaultProductionEndpoint
	}
	if strings.TrimSpace(out.BaseURL) == "" {
		if out.Environment == enums.EnvironmentProduction {
			out.BaseURL = out.ProductionEndpoint
		} else {
			out.BaseURL = out.SandboxEndpoint
		}
	}
	out.BaseURL = strings.TrimRight(strings.TrimSpace(out.BaseURL), "/")
	out.CompanyURL = strings.TrimRight(strings.TrimSpace(out.CompanyURL), "/")
	out.ClientID = strings.TrimSpace(out.ClientID)
	out.PrivateKey = normalizePEM(out.PrivateKey)
	out.PrivateKeyPath = strings.TrimSpace(out.PrivateKeyPath)
	out.ClientAssertion = strings.TrimSpace(out.ClientAssertion)
	out.SettlementAccountNumber = strings.TrimSpace(out.SettlementAccountNumber)
	out.SettlementAccountID = strings.TrimSpace(out.SettlementAccountID)
	out.BankCode = strings.TrimSpace(out.BankCode)
	if out.BankCode == "" {
		out.BankCode = DefaultBankCode
	}
	out.CallbackURL = strings.TrimSpace(out.CallbackURL)
	out.WebhookSecret = strings.TrimSpace(out.WebhookSecret)
	if out.AssertionTTL <= 0 {
		out.AssertionTTL = DefaultAssertionTTL
	}
	if out.TokenExpiryBuffer < 0 {
		out.TokenExpiryBuffer = DefaultTokenExpiryBuffer
	}
	if out.OAuthTimeout <= 0 {
		out.OAuthTimeout = DefaultOAuthTimeout
	}
	if out.RequestTimeout <= 0 {
		out.RequestTimeout = DefaultRequestTimeout
	}
	if out.MaxRateLimitRetries == 0 {
		out.MaxRateLimitRetries = DefaultMaxRateLimitRetry
	} else if out.MaxRateLimitRetries < 0 {
		out.MaxRateLimitRetries = 0
	}
	if out.RetryWait <= 0 {
		out.RetryWait = DefaultRetryWait
	}
	if out.MaxRetryAfterWait <= 0 {
		out.MaxRetryAfterWait = DefaultMaxRetryAfterWait
	}
	return out
}

// ConfigFromEnv populates a Config from SAFE_HAVEN_* (or SAFEHAVEN_*) environment variables.
func ConfigFromEnv() Config {
	envName := firstEnv("SAFE_HAVEN_ENVIRONMENT", "SAFEHAVEN_ENVIRONMENT")
	env := enums.EnvironmentSandbox
	if strings.EqualFold(envName, string(enums.EnvironmentProduction)) {
		env = enums.EnvironmentProduction
	}
	return Config{
		Environment:             env,
		BaseURL:                 firstEnv("SAFE_HAVEN_BASE_URL", "SAFEHAVEN_BASE_URL"),
		SandboxEndpoint:         firstEnv("SAFE_HAVEN_SANDBOX_ENDPOINT", "SAFEHAVEN_SANDBOX_ENDPOINT"),
		ProductionEndpoint:      firstEnv("SAFE_HAVEN_PRODUCTION_ENDPOINT", "SAFEHAVEN_PRODUCTION_ENDPOINT"),
		ClientID:                firstEnv("SAFE_HAVEN_CLIENT_ID", "SAFEHAVEN_CLIENT_ID"),
		CompanyURL:              firstEnv("SAFE_HAVEN_COMPANY_DOMAIN", "SAFE_HAVEN_COMPANY_URL", "SAFEHAVEN_COMPANY_URL"),
		PrivateKey:              firstEnv("SAFE_HAVEN_PRIVATE_KEY", "SAFEHAVEN_PRIVATE_KEY"),
		PrivateKeyPath:          firstEnv("SAFE_HAVEN_PRIVATE_KEY_PATH", "SAFEHAVEN_PRIVATE_KEY_PATH"),
		SettlementAccountNumber: firstEnv("SAFE_HAVEN_SETTLEMENT_ACCOUNT_NUMBER", "SAFEHAVEN_SETTLEMENT_ACCOUNT_NUMBER"),
		SettlementAccountID:     firstEnv("SAFE_HAVEN_SETTLEMENT_ACCOUNT_ID", "SAFEHAVEN_SETTLEMENT_ACCOUNT_ID"),
		BankCode:                firstEnv("SAFE_HAVEN_BANK_CODE", "SAFEHAVEN_BANK_CODE"),
		CallbackURL:             firstEnv("SAFE_HAVEN_CALLBACK_URL", "SAFEHAVEN_CALLBACK_URL"),
		WebhookSecret:           firstEnv("SAFE_HAVEN_WEBHOOK_SECRET", "SAFEHAVEN_WEBHOOK_SECRET"),
	}.normalized()
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" {
			return val
		}
	}
	return ""
}

func normalizePEM(raw string) string {
	return strings.TrimSpace(strings.ReplaceAll(raw, `\n`, "\n"))
}
