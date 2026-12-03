include .env
export

MIGRATIONS_DIR=./migrations
DB_DRIVER=postgres
SCHEMA=auth-service
COMPOSE_FILE=../docker-compose.deps.yaml

migrate-new:
	goose -dir $(MIGRATIONS_DIR) create $(NAME) sql

schema-up:
	docker compose -f $(COMPOSE_FILE) exec -T postgres \
		psql -U myuser -d mydb -v ON_ERROR_STOP=1 \
		-c 'CREATE SCHEMA IF NOT EXISTS "$(SCHEMA)"'

migrate-up: schema-up
	goose -dir $(MIGRATIONS_DIR) $(DB_DRIVER) "$(POSTGRES_DSN)" up

migrate-status:
	goose -dir $(MIGRATIONS_DIR) $(DB_DRIVER) "$(POSTGRES_DSN)" status

.PHONY: migrate-new migrate-up migrate-status schema-up
