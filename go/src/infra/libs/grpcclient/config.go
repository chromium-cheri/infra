// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package grpcclient provides a common configuration for specifiying
// clients of grpc services. It includes setup for default deadlines, retry
// policies, auth etc for users of grpc services.
package grpcclient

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
	return invoker(ctx, method, req, reply, cc, opts...)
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
