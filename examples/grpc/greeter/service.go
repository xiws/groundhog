// Package greeter 提供 gRPC demo 的服务端实现。
package greeter

import (
	"context"
	"fmt"

	greeterv1 "github.com/xiws/groundhog/examples/grpc/gen/greeter/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	// DefaultStreamCount 是 SayHelloStream 未指定 count 时返回的条数。
	DefaultStreamCount = 3
	// MaxStreamCount 是 SayHelloStream 允许的最大条数。
	MaxStreamCount = 100
)

// Service 是 greeterv1.GreeterServer 的示例实现。
type Service struct {
	greeterv1.UnimplementedGreeterServer
}

var _ greeterv1.GreeterServer = (*Service)(nil)

// NewService 创建 Greeter 服务实现。
func NewService() *Service {
	return &Service{}
}

// SayHello 实现一元 RPC：校验请求并返回一条问候。
func (s *Service) SayHello(ctx context.Context, req *greeterv1.HelloRequest) (*greeterv1.HelloReply, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name 不能为空")
	}
	return &greeterv1.HelloReply{Message: "Hello, " + req.GetName() + "!"}, nil
}

// SayHelloStream 实现服务端流式 RPC：逐条发送 count 条问候。
func (s *Service) SayHelloStream(req *greeterv1.HelloRequest, stream greeterv1.Greeter_SayHelloStreamServer) error {
	if req.GetName() == "" {
		return status.Error(codes.InvalidArgument, "name 不能为空")
	}

	count := int(req.GetCount())
	switch {
	case count == 0:
		count = DefaultStreamCount
	case count < 0 || count > MaxStreamCount:
		return status.Errorf(codes.InvalidArgument, "count 取值范围为 1..%d", MaxStreamCount)
	}

	for i := 1; i <= count; i++ {
		// 客户端取消或超时后立即停止发送。
		if err := stream.Context().Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		if err := stream.Send(&greeterv1.HelloReply{
			Message: fmt.Sprintf("Hello, %s! (%d/%d)", req.GetName(), i, count),
		}); err != nil {
			return err
		}
	}
	return nil
}
