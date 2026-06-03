.PHONY: tidy run-user run-order run-pay build clean docker-up docker-down

# 依赖整理
tidy:
	cd api && go mod tidy
	cd pkg && go mod tidy
	cd user-service && go mod tidy
	cd order-service && go mod tidy
	cd pay-service && go mod tidy

# 本地运行
run-user:
	cd user-service && go run ./cmd/server

run-order:
	cd order-service && go run ./cmd/server

run-pay:
	cd pay-service && go run ./cmd/server

# 构建二进制
build:
	cd user-service  && go build -o ../bin/user-service  ./cmd/server
	cd order-service && go build -o ../bin/order-service ./cmd/server
	cd pay-service   && go build -o ../bin/pay-service   ./cmd/server

clean:
	rm -rf bin/

# Docker
docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down
