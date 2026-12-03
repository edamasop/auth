# auth-service

JWT authentication for the Edamsop platform.

## Endpoints

| Method | Path | Auth |
|---|---|---|
| `POST` | `/v1/auth/register` | public |
| `POST` | `/v1/auth/login` | public |
| `GET` | `/v1/auth/me` | bearer |
| `GET` | `/health`, `/ready`, `/metrics` | public |

Tokens are HS256 JWTs signed with `AUTH_JWT_SECRET`. Every other service
verifies the same secret and reads the `uid`, `email` and `role` claims.

## Observability

HTTP requests create OpenTelemetry server spans and accept W3C `traceparent`
headers. PostgreSQL operations are traced as child spans. Set
`OTEL_EXPORTER_OTLP_ENDPOINT` to an OTLP/gRPC collector. Local runs default to
the project Tempo host (`http://172.24.241.67:4317`); Docker Compose overrides
this with `http://tempo:4317`. `LOKI_URL` optionally enables structured log
shipping. Both integrations are best effort and do not block startup.

## Roles

- `customer` — default role at registration;
- `admin` — can read any order/shipment and perform `PATCH /v1/shipments/{id}`.

The optional bootstrap admin is created on startup from `AUTH_ADMIN_EMAIL` and
`AUTH_ADMIN_PASSWORD`.

## Run

```bash
cp .env.example .env
make -C auth-service migrate-up
go build -o ../bin/auth-service .
cd auth-service && ../bin/auth-service
```

OpenAPI for the whole platform: [`openapi/edamsop.yaml`](openapi/edamsop.yaml).

Run the service checks from this directory with `go test ./...` and
`go vet ./...`. The repository workspace supplies the sibling `messaging`
module used for shared tracing and logging.
