# Contributing to `safehaven-go`

Contributions are welcome!

## Layout (Mirrors `safehaven-php`)

- `enums/` — Typed enums (`Environment`, `ResponseCode`, `TransferStatus`, `IdentityType`, `CreditCheckProvider`, `AmountControl`, `WebhookEventType`).
- `exceptions/` — Sentinel errors, `APIError`, envelope assertions, transport error classification.
- `interfaces/` — `Requestor` contract and shared request/response DTOs.
- `services/` — `AccountService`, `VirtualAccountService`, `TransferService`, `BeneficiaryService`, `BillingService`, `VerificationService`, `UssdPaymentService`, `CheckoutService`.
- `util/` — Phone normalization, name-enquiry freshness check, transfer status mapper.
- `laravel/` — Nested Go submodule isolating `go.laravel.com`.
- `examples/` — Runnable examples for each service and adapter.

## Verification

```bash
gofmt -w .
GOWORK=off go vet ./... && GOWORK=off go test -race ./...
(cd laravel && GOWORK=off go vet ./... && GOWORK=off go test -race ./...)
```
