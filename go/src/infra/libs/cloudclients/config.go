package cloudclients

import (
	"context"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/grpc"
)

// Config describes how to connect to a service.
type Config struct {
	// Address is the address of the service
	Address string
	// DefaultTimeoutMs is the default timeout for calls to this service.
	DefaultTimeoutMs int
}

func (c *Config) timeoutInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.DefaultTimeoutMs)*time.Millisecond)
	defer cancel()
	err := invoker(ctx, method, req, reply, cc, opts...)
	return err
}

// DefaultClientOptions returns grpc client options used for creating new instances of
// clients.
func (c *Config) DefaultClientOptions() []option.ClientOption {
	return []option.ClientOption{
		option.WithEndpoint(c.Address),
		option.WithGRPCDialOption(
			grpc.WithUnaryInterceptor(
				c.timeoutInterceptor,
			),
		),
	}
}
