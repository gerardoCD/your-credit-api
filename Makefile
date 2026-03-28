.PHONY: build run test test-integration test-coverage lint bench docker-up docker-down docker-logs clean

build:
	go build -o bin/credit-service ./cmd/server

run:
	go run ./cmd/server

test:
	go test -race -count=1 ./...

test-integration:
	go test -race -count=1 -tags=integration ./...

test-coverage:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run --concurrency=2 ./...

bench:
	go test -bench=. -benchmem ./internal/service/...

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f

clean:
	rm -rf bin/ coverage.out coverage.html
