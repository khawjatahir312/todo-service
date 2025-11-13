SHELL := /usr/bin/env bash

.PHONY: run docker-up docker-down test benchmark tidy fmt generate clean

run: docker-up
	go run ./cmd/server

docker-up:
	docker compose up -d

docker-down:
	docker compose down

test:
	go test ./...

benchmark:
	go test -bench=. -benchmem ./...

generate:
	go generate ./...

tidy:
	go mod tidy

fmt:
	gofmt -w ./cmd ./internal ./pkg

clean:
	docker compose down -v
