DATABASE_URL ?= postgres://localhost:5432/recosake_development?sslmode=disable
export DATABASE_URL

MIGRATE = migrate -path db/migrations -database "$$DATABASE_URL"

.PHONY: run test db-create migrate-up migrate-down migrate-new

run:
	go run .

test:
	go test ./...

db-create:
	createdb -h localhost recosake_development

migrate-up:
	$(MIGRATE) up

# 直前の1つだけ戻す
migrate-down:
	$(MIGRATE) down 1

# 例: make migrate-new name=create_breweries
migrate-new:
	migrate create -ext sql -dir db/migrations -seq $(name)
