.PHONY: build run test clean docker-build docker-run docker-stop docker-logs

# Variables
BINARY_NAME=server
DOCKER_IMAGE=mom-service

# Build
build:
	go build -o $(BINARY_NAME) ./cmd/server/main.go

# Run locally
run:
	go run ./cmd/server/main.go

# Run tests
test:
	go test -v ./...

# Clean
clean:
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe

# Tidy dependencies
tidy:
	go mod tidy

# Docker commands
docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-restart:
	docker-compose down && docker-compose up -d

# Development with hot reload (requires air)
dev:
	air

# Install air for hot reload
install-air:
	go install github.com/cosmtrek/air@latest
