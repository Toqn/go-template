# go-template

A minimal Go HTTP service skeleton using a ports-and-adapters layout.

## Using this template

Create a repository from the template, then rename the module:

```bash
make init MODULE=github.com/acme/billing
```

This updates `go.mod`, the imports, and the import rules in `.golangci.yml`. If
you rename some other way, update `.golangci.yml` too: `make lint` and CI fail
until it matches.

## Layout

| Path                   | Purpose                                                                 |
| ---------------------- | ----------------------------------------------------------------------- |
| `cmd/api`              | Entrypoint and composition root: wires config, logging, adapters, HTTP. |
| `api/v1`               | Public wire types (request/response bodies).                            |
| `internal/core`        | Domain types, business rules, and the interfaces they need. May import only stdlib (not `net/http` or `database/sql`) and other core packages. |
| `internal/adapters`    | Implementations of core's interfaces (DBs, queues, external APIs).      |
| `internal/transport`   | Inbound transports (HTTP handlers, gRPC, ...). Must not import adapters. |
| `internal/platform`    | Cross-cutting plumbing: config, logging, tracing.                       |
| `internal/testkit`     | Shared test helpers and fakes.                                          |

The import rules are enforced by `depguard` in `.golangci.yml`. Tests in
`internal/core` are exempt.

## Configuration

| Variable           | Default | Values                         |
| ------------------ | ------- | ------------------------------ |
| `APP_ENV`          | `dev`   | `dev`, `test`, `prod`          |
| `HTTP_ADDR`        | `:8080` | any `host:port`                |
| `LOG_LEVEL`        | `info`  | `debug`, `info`, `warn`, `error` (case-insensitive) |
| `SHUTDOWN_TIMEOUT` | `20s`   | Go duration, e.g. `25s`. Keep it above the 15s write timeout so in-flight requests can finish. |

## Make targets

```bash
make run    # build and start the server
make test   # go test -race -shuffle=on ./...
make lint   # golangci-lint (pinned version, fetched via go run)
make all    # fmt, lint, test, build
```

## Endpoints

- `GET /healthz` returns `{"status":"ok"}`.

Every response carries an `X-Request-ID` header. A well-formed incoming
`X-Request-ID` is reused; otherwise a random one is generated.
