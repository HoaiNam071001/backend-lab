.PHONY: help up up-kafka up-obs down reset-db psql redis-cli gen test race vet fmt new

DATABASE_URL ?= postgres://lab:lab@localhost:5432/lab?sslmode=disable

help: ## Liệt kê lệnh
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-12s %s\n",$$1,$$2}'

up: ## Chạy Postgres và Redis
	docker compose up -d --wait postgres redis

up-kafka: ## Chạy thêm Kafka
	docker compose --profile kafka up -d kafka

up-obs: ## Chạy thêm Jaeger
	docker compose --profile obs up -d jaeger

down: ## Dừng mọi container (giữ dữ liệu)
	docker compose --profile kafka --profile obs down

reset-db: ## Xóa sạch dữ liệu Postgres và tạo lại
	docker compose --profile kafka --profile obs down -v
	docker compose up -d --wait postgres redis

psql: ## Mở psql
	docker exec -it lab-postgres psql -U lab -d lab

redis-cli: ## Mở redis-cli
	docker exec -it lab-redis redis-cli

gen: ## Sinh thư mục chủ đề và docs/PLAN.md từ docs/topics.txt
	go run ./scripts/gen

test: ## Chạy test (cần make up trước)
	DATABASE_URL="$(DATABASE_URL)" go test ./...

race: ## Chạy test với race detector
	DATABASE_URL="$(DATABASE_URL)" go test -race ./...

vet: ## go vet
	go vet ./...

fmt: ## gofmt
	gofmt -s -w .
