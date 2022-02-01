// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
)

// TsmonInterceptor takes a request, examines its GRPC code, and increments a metric.
// The response returned by the handler function is returned unmodified.
func tsmonInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	resp, err := handler(ctx, req)
	code := codes.OK
	if err != nil {
		code = grpc.Code(err)
	}
	karteGRPCServerCount.Add(ctx, 1, info.FullMethod, int(code))
	return resp, err
}
