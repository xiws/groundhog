// Command client 是 gRPC demo 客户端，演示一元 RPC 与服务端流式 RPC。
//
//	go run ./examples/grpc/client -addr localhost:50051 -name groundhog -count 3
package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log/slog"
	"os"
	"time"

	greeterv1 "github.com/xiws/groundhog/examples/grpc/gen/greeter/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := flag.String("addr", "localhost:50051", "gRPC 服务地址")
	name := flag.String("name", "groundhog", "问候对象")
	count := flag.Int("count", 3, "流式 RPC 返回条数")
	timeout := flag.Duration("timeout", 5*time.Second, "整个调用的超时时间")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("连接失败", "addr", *addr, "err", err)
		os.Exit(1)
	}
	defer func() { _ = conn.Close() }()

	client := greeterv1.NewGreeterClient(conn)

	// 一元 RPC。
	resp, err := client.SayHello(ctx, &greeterv1.HelloRequest{Name: *name})
	if err != nil {
		slog.Error("SayHello 调用失败", "err", err)
		os.Exit(1)
	}
	slog.Info("SayHello", "message", resp.GetMessage())

	// 服务端流式 RPC。
	stream, err := client.SayHelloStream(ctx, &greeterv1.HelloRequest{
		Name:  *name,
		Count: int32(*count),
	})
	if err != nil {
		slog.Error("SayHelloStream 调用失败", "err", err)
		os.Exit(1)
	}
	for {
		reply, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			slog.Error("SayHelloStream 接收失败", "err", err)
			os.Exit(1)
		}
		slog.Info("SayHelloStream", "message", reply.GetMessage())
	}
	slog.Info("调用完成")
}
