# 在仓库根目录构建：docker build -f order-service/Dockerfile .
FROM golang:1.24-alpine AS builder

WORKDIR /workspace
COPY go.work ./
COPY api/        ./api/
COPY pkg/        ./pkg/
COPY user-service/   ./user-service/
COPY order-service/  ./order-service/
COPY pay-service/    ./pay-service/

WORKDIR /workspace/order-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/app .
EXPOSE 8082 50052
CMD ["./app"]
