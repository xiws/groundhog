# gRPC Demo

一个最小但完整的 Go gRPC 示例：protobuf 定义 → 生成代码 → 服务端 → 客户端 → 进程内集成测试。

```
examples/grpc/
├── proto/greeter/v1/greeter.proto   # 服务与消息定义
├── gen/greeter/v1/                  # protoc 生成的 Go 代码（已提交）
├── greeter/service.go               # Greeter 服务实现（一元 + 服务端流式）
├── greeter/service_test.go          # 基于 bufconn 的集成测试
├── server/main.go                   # 服务端入口
└── client/main.go                   # 客户端入口
```

## 运行

终端 1：启动服务端（默认监听 `:50051`，并注册了 reflection，方便 grpcurl 调试）

```bash
go run ./examples/grpc/server
```

终端 2：调用一元 RPC 与流式 RPC

```bash
go run ./examples/grpc/client -addr localhost:50051 -name groundhog -count 3
```

预期输出（日志由 `log/slog` 默认 handler 打印，前面的时间戳会随运行时间变化）：

```
2026/12/07 21:53:37 INFO SayHello message="Hello, groundhog!"
2026/12/07 21:53:37 INFO SayHelloStream message="Hello, groundhog! (1/3)"
2026/12/07 21:53:37 INFO SayHelloStream message="Hello, groundhog! (2/3)"
2026/12/07 21:53:37 INFO SayHelloStream message="Hello, groundhog! (3/3)"
2026/12/07 21:53:37 INFO 调用完成
```

## 测试

```bash
go test ./examples/grpc/...
```

测试使用 `google.golang.org/grpc/test/bufconn` 在进程内启动真实 gRPC 服务，
覆盖一元调用、参数校验、流式条数、默认条数与越界错误码，无需占用端口。

## 修改 proto 后重新生成

先安装 `protoc`、`protoc-gen-go`、`protoc-gen-go-grpc`：

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

然后在仓库根目录执行 `make demo-proto`，等价于：

```bash
protoc -I examples/grpc/proto \
  --go_out=examples/grpc/gen --go_opt=paths=source_relative \
  --go-grpc_out=examples/grpc/gen --go-grpc_opt=paths=source_relative \
  examples/grpc/proto/greeter/v1/greeter.proto
```

生成代码已提交到仓库，因此仅运行 demo 时无需安装上述工具。

## 可选：用 grpcurl 调试

服务端已开启 reflection：

```bash
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext -d '{"name":"groundhog"}' localhost:50051 greeter.v1.Greeter/SayHello
```
