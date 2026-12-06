ifneq (,$(wildcard ./.env))
	include .env
	export
endif

MIGRATE := $(shell go env GOPATH)/bin/migrate

.PHONY: db-up db-down migrate-up migrate-down migrate-create run test

db-up:
	docker compose up -d

db-down:
	docker compose down

migrate-up:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	$(MIGRATE) create -ext sql -dir migrations -seq $(name)

run:
	go run ./cmd/api

test:
	go test -v ./...