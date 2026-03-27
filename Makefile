.PHONY: run build test tidy lint seed

run:
	go run ./cmd/api

build:
	go build -o bin/alwrite ./cmd/api

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

seed:
	psql $$DATABASE_URL -f scripts/sql