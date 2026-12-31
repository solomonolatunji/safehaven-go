package safehavenlaravel

import (
	"context"
	"io"
	"net/http"

	"github.com/solomonolatunji/safehaven-go"
	"github.com/solomonolatunji/safehaven-go/enums"
	"github.com/solomonolatunji/safehaven-go/interfaces"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type Options struct {
	Client           *safehaven.Client
	WebhookPath      string
	SignatureHeader  string
	AllowPlainSecret bool
	OnWebhook        func(ctx context.Context, event *interfaces.WebhookEvent) error
}

type Package struct {
	client *safehaven.Client
	opts   Options
}

func New(opts Options) *Package {
	if opts.WebhookPath == "" {
		opts.WebhookPath = "/webhooks/safehaven"
	}
	if opts.SignatureHeader == "" {
		opts.SignatureHeader = "X-SafeHaven-Signature"
	}
	return &Package{client: opts.Client, opts: opts}
}

func (p *Package) Client() *safehaven.Client { return p.client }

func From(ctx context.Context) *safehaven.Client {
	return laravel.ServicesOf[*safehaven.Client](ctx)
}

func (p *Package) Register(app *laravel.Registrar) error {
	if p.client == nil {
		env := app.Env()
		cfg := safehaven.Config{
			Environment:             enums.Environment(env.String("SAFE_HAVEN_ENVIRONMENT", string(enums.EnvironmentSandbox))),
			BaseURL:                 env.String("SAFE_HAVEN_BASE_URL", ""),
			ClientID:                env.String("SAFE_HAVEN_CLIENT_ID", ""),
			CompanyURL:              env.String("SAFE_HAVEN_COMPANY_DOMAIN", ""),
			PrivateKey:              env.String("SAFE_HAVEN_PRIVATE_KEY", ""),
			PrivateKeyPath:          env.String("SAFE_HAVEN_PRIVATE_KEY_PATH", ""),
			SettlementAccountNumber: env.String("SAFE_HAVEN_SETTLEMENT_ACCOUNT_NUMBER", ""),
			SettlementAccountID:     env.String("SAFE_HAVEN_SETTLEMENT_ACCOUNT_ID", ""),
			BankCode:                env.String("SAFE_HAVEN_BANK_CODE", safehaven.DefaultBankCode),
			CallbackURL:             env.String("SAFE_HAVEN_CALLBACK_URL", ""),
			WebhookSecret:           env.String("SAFE_HAVEN_WEBHOOK_SECRET", ""),
		}
		p.client = safehaven.NewClient(cfg)
	}

	app.Services(p.client)

	if p.opts.OnWebhook != nil {
		app.Bare(func(route *routing.Router, _ *config.Config) {
			route.Post(p.opts.WebhookPath, web.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer r.Body.Close()
				raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
				if err != nil {
					http.Error(w, "unable to read body", http.StatusBadRequest)
					return
				}
				secret := p.client.Config().WebhookSecret
				if secret != "" {
					sig := r.Header.Get(p.opts.SignatureHeader)
					if !safehaven.VerifyWebhookSignature(raw, sig, secret, p.opts.AllowPlainSecret) {
						http.Error(w, "invalid signature", http.StatusUnauthorized)
						return
					}
				}
				event, err := safehaven.ParseWebhookEvent(raw)
				if err != nil {
					http.Error(w, "invalid webhook payload", http.StatusBadRequest)
					return
				}
				if err := p.opts.OnWebhook(r.Context(), event); err != nil {
					http.Error(w, "webhook handler failed", http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
			})))
		})
	}
	return nil
}
