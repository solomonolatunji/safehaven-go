# safehaven-go

Framework-neutral Go SDK for SafeHaven MFB API (`github.com/solomonolatunji/safehaven-go`).

## Architecture (Mirrors `safehaven-php`)

- `enums/`, `exceptions/`, `interfaces/`, `services/`, `transport/`, `util/`
- Root module must never depend on `go.laravel.com`.
- Laravel Go adapter lives in the nested `laravel/` submodule.
- No VitePress `docs/` folder — `README.md`, `CONTRIBUTING.md`, and `examples/` are sufficient.
- Never auto-retry money-moving `POST` calls on timeout or `429`.

## Validation

```bash
gofmt -w .
GOWORK=off go vet ./... && GOWORK=off go test -race ./...
(cd laravel && GOWORK=off go vet ./... && GOWORK=off go test -race ./...)
```
