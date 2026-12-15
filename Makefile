help:
	@echo "Available commands:"
	@echo " make build			-	Build the application"
	@echo " make dev			-	Run the application"

build:
	go build -o bin/app ./cmd/api


run: 
	go run ./cmd/api

dev: 
	go run ./cmd/api

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ecommerce_shop?sslmode=disabled" up

migrate-down:
	migrate -path db/migrations -database "postgresql://postgres:password@localhost:5432/ecommerce_shop?sslmode=disabled" down

docker-up:
	docker compose -f docker/docker-compose.yml up -d

docker-down:
	docker compose -f docker/docker-compose.yml down

