.PHONY: help up up-kafka up-chaos up-obs down reset-db psql redis-cli gen test race lint vet fmt ui web-install web-build dev

DATABASE_URL ?= postgres://lab:lab@localhost:5432/lab?sslmode=disable

help: ## Liệt kê lệnh
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-12s %s\n",$$1,$$2}'

up: ## Chạy Postgres và Redis
	docker compose up -d --wait postgres redis

up-kafka: ## Chạy thêm Kafka
	docker compose --profile kafka up -d kafka

up-chaos: ## Chạy thêm Toxiproxy (giả lập lỗi mạng)
	docker compose --profile chaos up -d toxiproxy

up-obs: ## Chạy thêm Jaeger
	docker compose --profile obs up -d jaeger

down: ## Dừng mọi container (giữ dữ liệu)
	docker compose --profile kafka --profile obs --profile chaos down

reset-db: ## Xóa sạch dữ liệu Postgres và tạo lại
	docker compose --profile kafka --profile obs --profile chaos down -v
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

lint: ## golangci-lint (cài: https://golangci-lint.run)
	golangci-lint run ./...

vet: ## go vet
	go vet ./...

fmt: ## gofmt
	gofmt -s -w .

web-install: ## Cài dependency của giao diện
	cd web && npm install

web-build: ## Build giao diện vào web/dist (được nhúng vào binary)
	cd web && npm run build

ui: web-build ## Build giao diện rồi chạy server tại http://127.0.0.1:8080
	go run ./cmd/labui

dev: ## Server Go (:8080) + vite dev (http://localhost:5173), tự reload giao diện
	@trap 'kill 0' INT TERM EXIT; go run ./cmd/labui & (cd web && npm run dev) & wait
