.PHONY: up down test cover help

up:
	docker-compose up -d --build

down:
	docker-compose down

test:
	go test -v ./...

cover:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint:
	golangci-lint run ./...

seed:
	go run internal/cmd/seed/main.go

swagger:
	swag init -g internal/cmd/main.go --parseDependency --parseInternal

help:
	@echo "Commands:"
	@echo "  make up         - Start docker containers"
	@echo "  make down       - Stop docker containers"
	@echo "  make test       - Run all tests"
	@echo "  make cover      - Show total test coverage"
