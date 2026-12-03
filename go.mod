module github.com/edamasop/auth

go 1.26.0

require (
	github.com/edamasop/observability v0.0.0-20261203033606-64f5427ae633
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/jackc/pgx/v5 v5.13.0
	github.com/joho/godotenv v1.5.1
	github.com/sirupsen/logrus v1.10.2
	golang.org/x/crypto v0.46.0
)

replace github.com/edamasop/observability => ../observability

require go.opentelemetry.io/otel/sdk v1.47.0

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)
