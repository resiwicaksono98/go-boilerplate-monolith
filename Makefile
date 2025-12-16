APP_NAME=go-boilerplate-monolith

.PHONY: run build tidy test migrate-up migrate-down sqlc-generate

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

test:
	go test ./...

migrate-up:
	dbmate up

migrate-down:
	dbmate down

sqlc-generate:
	sqlc generate

