# 在仓库根目录构建：docker build -f user-service/Dockerfile .
FROM golang:1.24-alpine AS builder

WORKDIR /workspace

# 复制 workspace 与全部 module 源码
COPY go.work ./
COPY api/        ./api/
COPY pkg/        ./pkg/
COPY user-service/   ./user-service/
COPY order-service/  ./order-service/
COPY pay-service/    ./pay-service/

WORKDIR /workspace/user-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/app .
EXPOSE 8081 50051
CMD ["./app"]
