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

## Safe Haven MFB SDK Suite

All five SDKs share consistent coverage for RS256 OAuth2 authentication, virtual accounts, NIP transfers, BVN/NIN verification, VAS bills, and webhook validation:

| Language | Repository | Package | Highlights |
| --- | --- | --- | --- |
| **TypeScript / Node.js** | [`solomonolatunji/safehaven-ts`](https://github.com/solomonolatunji/safehaven-ts) | [`safehaven` (npm)](https://www.npmjs.com/package/safehaven) | Adapters for NestJS, Express, Fastify, Hono, Next.js, and AdonisJS. |
| **Rust** | [`solomonolatunji/safehaven-rust`](https://github.com/solomonolatunji/safehaven-rust) | [`safehaven` (crates.io)](https://crates.io/crates/safehaven) | Async Tokio client with Axum, Actix-web, and `laravel-rust` adapters. |
| **Python** | [`solomonolatunji/safehaven-py`](https://github.com/solomonolatunji/safehaven-py) | [`safehaven-py` (PyPI)](https://pypi.org/project/safehaven-py/) | Sync/async `httpx` client with Django, FastAPI, and Flask adapters. |
| **Go** | [`solomonolatunji/safehaven-go`](https://github.com/solomonolatunji/safehaven-go) | [`pkg.go.dev`](https://pkg.go.dev/github.com/solomonolatunji/safehaven-go) | Hardened client with [`go.laravel.com`](https://go.laravel.com) submodule support. |
| **PHP / Laravel** | [`solomonolatunji/safehaven`](https://github.com/solomonolatunji/safehaven) | [`eminisolomon/safehaven` (Packagist)](https://packagist.org/packages/eminisolomon/safehaven) | Laravel v4 integration, Checkout JS, and mock client. |

## License

MIT
