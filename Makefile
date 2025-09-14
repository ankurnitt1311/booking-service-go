APP_NAME=booking-service
DOCKER_COMPOSE=docker-compose

.PHONY: build run up down logs test migrate

# Build the Go binary
build:
	go build -o bin/$(APP_NAME) ./cmd

# Run locally (requires local Postgres + Redis running)
run:
	DATABASE_URL="postgres://postgres:password@localhost:5432/bookings?sslmode=disable" \
	REDIS_ADDR="localhost:6379" \
	ADDR=":8080" \
	go run ./cmd

# Start with docker-compose (Postgres + Redis + Service)
up:
	$(DOCKER_COMPOSE) up --build -d

# Stop containers
down:
	$(DOCKER_COMPOSE) down

# See service logs
logs:
	$(DOCKER_COMPOSE) logs -f booking-service

# Run unit tests
test:
	go test ./...

# Initialize DB schema inside Postgres container
migrate:
	docker exec -i booking-service_postgres_1 psql -U postgres -d bookings < migrations/init.sql
