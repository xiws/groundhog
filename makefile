# groundhog 常用开发命令
.PHONY: help build test vet fmt demo-proto demo-server demo-client demo-test

# 列出可用的 target
help:
	@echo "build        构建全部包"
	@echo "test         运行全部测试"
	@echo "vet          go vet 检查"
	@echo "fmt          gofmt 格式化"
	@echo "demo-proto   由 proto 重新生成 gRPC 代码（需 protoc 与插件）"
	@echo "demo-server  启动 gRPC demo 服务端 (:50051)"
	@echo "demo-client  运行 gRPC demo 客户端"
	@echo "demo-test    只跑 gRPC demo 测试"

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

demo-proto:
	protoc -I examples/grpc/proto \
		--go_out=examples/grpc/gen --go_opt=paths=source_relative \
		--go-grpc_out=examples/grpc/gen --go-grpc_opt=paths=source_relative \
		examples/grpc/proto/greeter/v1/greeter.proto

demo-server:
	go run ./examples/grpc/server -addr :50051

demo-client:
	go run ./examples/grpc/client -addr localhost:50051 -name groundhog -count 3

demo-test:
	go test ./examples/grpc/...
