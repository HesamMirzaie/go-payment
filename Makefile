# Database migrations. Pick another service with SERVICE=auth, for example.
# Select the service database and build the migration command for it.
SERVICE ?= wallet
DB_URL  ?= postgres://payments:payments@localhost:5433/$(SERVICE)?sslmode=disable
MIGRATE := migrate -path db/$(SERVICE)/migrations -database "$(DB_URL)"
.PHONY: migrate-up migrate-down migrate-version migrate-new
migrate-up:
	@$(MIGRATE) up
migrate-down:
	@$(MIGRATE) down 1
migrate-version:
	@$(MIGRATE) version
migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	migrate create -ext sql -dir db/$(SERVICE)/migrations -seq $(name)

.PHONY: generate
generate:
	@sqlc generate

WALLET_TEST_DATABASE_URL ?= postgres://payments:payments@localhost:5433/wallet?sslmode=disable
export WALLET_TEST_DATABASE_URL

test:
	@go test -count=1 $(TESTFLAGS) ./...


.PHONY: run-wallet

#run the wallet service against the local database, stamped with a git version.
VERSION ?= $(shell git describe --always --dirty)

run-wallet:
	@go build -ldflags "-X main.version=$(VERSION)" -o bin/wallet.exe ./cmd/wallet
	@set "WALLET_DATABASE_URL=$(DB_URL)" && bin\wallet.exe
