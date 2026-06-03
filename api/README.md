# API 契约（proto 定义）

存放跨服务共享的 gRPC / Protobuf 契约。

## 生成 Go 代码

```bash
# 安装 protoc 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 在仓库根目录执行
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       api/user/v1/user.proto \
       api/order/v1/order.proto \
       api/pay/v1/pay.proto
```

## 引用方式

```go
import userv1 "github.com/gin-micro/api/user/v1"
```
