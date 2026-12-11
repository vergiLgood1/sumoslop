DATABASE_URL ?= postgres://sumoslop:sumoslop@localhost:5432/sumoslop?sslmode=disable
MIGRATE ?= docker compose run --rm migrate

.PHONY: run test test-integration migrate-up migrate-down lint

run:
	go run ./cmd/server

test:
	go test ./...

test-integration:
	go test -tags integration ./... -race

migrate-up:
	$(MIGRATE) -path /migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path /migrations -database "$(DATABASE_URL)" down 1

lint:
	go vet ./...
