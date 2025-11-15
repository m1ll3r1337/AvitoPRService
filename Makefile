include .env
export

.PHONY: lint build run migrate-up migrate-down
lint:
	golangci-lint run

build:
	go build cmd/main.go

run: build
	./main

migrate-up:
	goose -dir migration postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migration postgres "$(DATABASE_URL)" down
