# Database migrations. Pick another service with SERVICE=auth, for example.
# Select the service database and build the migration command for it.
SERVICE ?= wallet
DB_URL  ?= postgres://payments:payments@localhost:5433/$(SERVICE)?sslmode=disable
MIGRATE := migrate -path db/$(SERVICE)/migrations -database "$(DB_URL)"
.PHONY: migrate-up migrate-down migrate-version migrate-new
migrate-up:
	# Apply every migration that has not yet run.
	@$(MIGRATE) up
migrate-down:
	# Revert the most recent migration.
	@$(MIGRATE) down 1
migrate-version:
	# Print the currently applied migration version.
	@$(MIGRATE) version
migrate-new:
	# Create a numbered migration pair from the supplied name.
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	migrate create -ext sql -dir db/$(SERVICE)/migrations -seq $(name)

.PHONY:
generate:
	# Regenerate the typed database query package.
	@sqlc generate

WALLET_TEST_DATABASE_URL ?= postgres://payments:payments@localhost:5433/wallet?sslmode=disable
export WALLET_TEST_DATABASE_URL

test:
	# Run the Go test suite without reusing cached results.
	@go test -count=1 $(TESTFLAGS) ./...
