.PHONY: dev test build docker-up

dev:
	cd web && npm run build
	go run ./cmd/rakshak

test:
	go test -race -v ./...
	cd ml-sidecar && pytest -v

build:
	cd web && npm run build
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/rakshak ./cmd/rakshak

docker-up:
	docker compose -f deploy/docker-compose.yml up --build -d
