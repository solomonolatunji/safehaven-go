# safehaven-go (`github.com/solomonolatunji/safehaven-go`)

Framework-neutral Go SDK for the SafeHaven MFB API, plus an isolated `laravel/` submodule for `go.laravel.com`.

## Layout

- `enums/` — Strongly typed constants & NIBSS response code helpers.
- `exceptions/` — `APIError`, sentinel errors, envelope/transport error mapping.
- `interfaces/` — `Requestor` contract, `FlexInt64`, `Envelope[T]`, DTOs.
- `services/` — `AccountService`, `VirtualAccountService`, `TransferService`, `BeneficiaryService`, `BillingService`, `VerificationService`, `UssdPaymentService`, `CheckoutService`.
- `transport/` — OAuth2 token management (RS256 assertion, single-flight refresh) and HTTP requestor.
- `util/` — `NormalizeNGPhone`, `AssertFreshNameEnquiry`, `MapTransferStatus`.
- `laravel/` — Isolated `go.laravel.com` package adapter (`github.com/solomonolatunji/safehaven-go/laravel`).
- `examples/` — Runnable examples for every service, webhooks, and offline mock mode.

## Quick Start

```go
client := safehaven.NewClientFromEnv()
banks, err := client.Transfer.GetBanks(ctx)
```

## Verification

```bash
GOWORK=off go vet ./... && GOWORK=off go test -race ./...
```

## License

MIT
