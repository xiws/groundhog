package greeter

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"

	greeterv1 "github.com/xiws/groundhog/examples/grpc/gen/greeter/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// newTestClient 用 bufconn 在进程内启动一个真实的 gRPC 服务，并返回客户端。
func newTestClient(t *testing.T) greeterv1.GreeterClient {
	t.Helper()

	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	greeterv1.RegisterGreeterServer(srv, NewService())
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("创建连接失败: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return greeterv1.NewGreeterClient(conn)
}

func TestSayHello(t *testing.T) {
	client := newTestClient(t)

	reply, err := client.SayHello(context.Background(), &greeterv1.HelloRequest{Name: "groundhog"})
	if err != nil {
		t.Fatalf("SayHello 返回错误: %v", err)
	}
	if got, want := reply.GetMessage(), "Hello, groundhog!"; got != want {
		t.Fatalf("SayHello = %q, want %q", got, want)
	}
}

func TestSayHelloEmptyName(t *testing.T) {
	client := newTestClient(t)

	_, err := client.SayHello(context.Background(), &greeterv1.HelloRequest{})
	if got := status.Code(err); got != codes.InvalidArgument {
		t.Fatalf("SayHello 错误码 = %v, want %v (err=%v)", got, codes.InvalidArgument, err)
	}
}

func TestSayHelloStream(t *testing.T) {
	client := newTestClient(t)

	stream, err := client.SayHelloStream(context.Background(), &greeterv1.HelloRequest{
		Name:  "groundhog",
		Count: 3,
	})
	if err != nil {
		t.Fatalf("SayHelloStream 返回错误: %v", err)
	}

	var messages []string
	for {
		reply, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Recv 返回错误: %v", err)
		}
		messages = append(messages, reply.GetMessage())
	}

	want := []string{
		"Hello, groundhog! (1/3)",
		"Hello, groundhog! (2/3)",
		"Hello, groundhog! (3/3)",
	}
	if len(messages) != len(want) {
		t.Fatalf("收到 %d 条消息, want %d: %v", len(messages), len(want), messages)
	}
	for i := range want {
		if messages[i] != want[i] {
			t.Fatalf("第 %d 条消息 = %q, want %q", i+1, messages[i], want[i])
		}
	}
}

func TestSayHelloStreamDefaultCount(t *testing.T) {
	client := newTestClient(t)

	stream, err := client.SayHelloStream(context.Background(), &greeterv1.HelloRequest{Name: "groundhog"})
	if err != nil {
		t.Fatalf("SayHelloStream 返回错误: %v", err)
	}

	var n int
	for {
		_, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Recv 返回错误: %v", err)
		}
		n++
	}
	if n != DefaultStreamCount {
		t.Fatalf("收到 %d 条消息, want %d", n, DefaultStreamCount)
	}
}

func TestSayHelloStreamCountOutOfRange(t *testing.T) {
	client := newTestClient(t)

	stream, err := client.SayHelloStream(context.Background(), &greeterv1.HelloRequest{
		Name:  "groundhog",
		Count: MaxStreamCount + 1,
	})
	if err != nil {
		t.Fatalf("SayHelloStream 返回错误: %v", err)
	}
	if _, err := stream.Recv(); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Recv 错误码 = %v, want %v (err=%v)", status.Code(err), codes.InvalidArgument, err)
	}
}
