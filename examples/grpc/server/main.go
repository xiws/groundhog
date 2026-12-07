// Command server 启动 gRPC demo 服务端。
//
//	go run ./examples/grpc/server -addr :50051
package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	greeterv1 "github.com/xiws/groundhog/examples/grpc/gen/greeter/v1"
	"github.com/xiws/groundhog/examples/grpc/greeter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", ":50051", "gRPC 服务监听地址")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		slog.Error("监听失败", "addr", *addr, "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer()
	greeterv1.RegisterGreeterServer(srv, greeter.NewService())
	// 注册反射服务，方便 grpcurl 等工具直接调试。
	reflection.Register(srv)

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("gRPC 服务已启动", "addr", lis.Addr().String())
		serveErr <- srv.Serve(lis)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serveErr:
		if err != nil {
			slog.Error("服务异常退出", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("收到退出信号，开始优雅关闭")
	}

	stopped := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
		slog.Info("已关闭")
	case <-time.After(5 * time.Second):
		slog.Warn("优雅关闭超时，强制停止")
		srv.Stop()
	}
}
