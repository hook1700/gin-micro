# gin-micro

基于 Gin + gRPC 的微服务示例项目（Monorepo）。

## 目录结构

```
gin-micro/
├── api/              # 共享 proto 定义（user/order/pay）
├── pkg/              # 公共基础库（logger/consul/trace/sentinel/response）
├── user-service/     # 用户服务   HTTP :8081  gRPC :50051
├── order-service/    # 订单服务   HTTP :8082  gRPC :50052
├── pay-service/      # 支付服务   HTTP :8083  gRPC :50053
├── go.work           # Go workspace 管理多 module
├── Makefile          # 构建/运行脚本
└── docker-compose.yml
```

## 快速开始

### 1. 启动依赖（Consul + Jaeger）

```bash
docker-compose up -d consul jaeger
```

- Consul UI: http://localhost:8500
- Jaeger UI: http://localhost:16686

### 2. 本地运行单个服务

```bash
make run-user
make run-order
make run-pay
```

### 3. 全量容器化运行

```bash
docker-compose up --build
```

### 4. 健康检查

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
```

## 添加新服务

1. 在根目录创建 `xxx-service/`，参考已有服务结构
2. 在 `go.work` 的 `use` 块加入 `./xxx-service`
3. 在 `api/xxx/v1/` 添加 proto 定义
4. 在 `Makefile` 与 `docker-compose.yml` 加入新服务条目

## 公共代码使用

```go
import (
    "github.com/gin-micro/pkg/logger"
    "github.com/gin-micro/pkg/registry/consul"
    "github.com/gin-micro/pkg/trace"
)
```
