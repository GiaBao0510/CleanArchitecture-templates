.PHONY: help up down logs \
	run-api run-worker \
	build-api build-worker \
	wire sqlc proto \
	test test-race test-integration \
	lint migrate-up migrate-down kafka-topics

COMPOSE := docker compose -f deployments/docker/docker-compose.yml
CONFIG_PATH ?= configs/local.yaml

help:
	@echo "up						Start infrastructure"
	@echo "down						Stop infrastructure"
	@echo "run-api					Run API"
	@echo "run-worker				Run worker"
	@echo "wire						Generate DI code"
	@echo "sqlc						Generate database queries"
	@echo "proto					Generate Protobuf code"
	@echo "test						Run unit tests"
	@echo "test-integration			Run integration tests"

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

run-api:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/api

run-worker:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/worker

build-api:
	go build -o bin/api ./cmd/api

build-worker:
	go build -o bin/worker ./cmd/worker

wire:
	cd cmd/api/wire && wire
	cd cmd/worker/wire && wire

sqlc:
	sqlc generate -f configs/sqlc.postgre.yaml
	sqlc generate -f configs/sqlc.mysql.yaml

proto:
	buf generate --template configs/buf.gen.yaml 

test:
	go test ./internal/... ./cmd/...

test-race:
	go test -race ./internal/... ./cmd/...

test-integration:
	go test -tags=integration -v ./test/integration/...

linit:
	golangci-lint run ./...

migrate-up:
	migrate -path db/migrations/postgres \
		-database "$${DB_DSN}" up

migrate-down:
	migrate -path db/migrations/postgres \
		-database "$${DB_DSN}" down 1

kafka-topics:
	@for t in user.events order.events product.events events.dlq; do \
		docker compose -f deployments/docker/docker-compose.yml exec -T kafka \
		/opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 \
		--create --if-not-exists --topic $$t --partitions 3 --replication-factor 1; \
	done	