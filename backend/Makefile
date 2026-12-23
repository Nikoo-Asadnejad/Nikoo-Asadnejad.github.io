.PHONY: setup check test integration build up down seed migrate
setup:
	go mod tidy
check:
	@test -z "$$(gofmt -l cmd internal test)" || (gofmt -l cmd internal test; exit 1)
	go vet ./...
	go test -race ./...
	go build ./cmd/...
test:
	go test ./...
integration:
	go test -count=1 -v ./test/integration
build:
	docker compose build
up:
	docker compose up --build -d
down:
	docker compose down
seed:
	go run ./cmd/seed
migrate:
	go run ./cmd/migrate
