# 在仓库根目录构建：docker build -f pay-service/Dockerfile .
FROM golang:1.24-alpine AS builder

WORKDIR /workspace
COPY go.work ./
COPY api/        ./api/
COPY pkg/        ./pkg/
COPY user-service/   ./user-service/
COPY order-service/  ./order-service/
COPY pay-service/    ./pay-service/

WORKDIR /workspace/pay-service
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/app .
EXPOSE 8083 50053
CMD ["./app"]
