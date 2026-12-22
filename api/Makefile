DATABASE_URL ?= postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable
# In-container migrations talk to the compose service name, not to the host port.
MIGRATE ?= docker compose run --rm migrate

.PHONY: run test test-integration migrate-up migrate-down lint

run:
	@set -a; if [ -f .env ]; then . ./.env; fi; set +a; \
	DATABASE_URL="$${DATABASE_URL:-$(DATABASE_URL)}" go run ./cmd/server

test:
	go test ./...

test-integration:
	go test -tags integration ./... -race

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down 1

lint:
	go vet ./...
