// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/golang/protobuf/ptypes/empty"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type lroManager struct {
	mu sync.Mutex
	// Mapping of Operation name to Operation.
	lros map[string]*longrunning.Operation
}

func newLROManager() *lroManager {
	return &lroManager{
		lros: make(map[string]*longrunning.Operation),
	}
}

func (manager *lroManager) InsertOperation(ctx context.Context, in *longrunning.Operation) error {
	name := in.Name
	manager.mu.Lock()
	defer manager.mu.Unlock()
	_, ok := manager.lros[name]
	if !ok {
		manager.lros[name] = in
		return nil
	}
	return status.Error(codes.InvalidArgument, fmt.Sprintf("Operation name (%s) is already being managed", name))
}

func (manager *lroManager) ListOperations(ctx context.Context, in *longrunning.ListOperationsRequest) (*longrunning.ListOperationsResponse, error) {
	ops := make([]*longrunning.Operation, 0, len(manager.lros))
	manager.mu.Lock()
	defer manager.mu.Unlock()
	for _, v := range manager.lros {
		ops = append(ops, v)
	}
	return &longrunning.ListOperationsResponse{
		Operations: ops,
	}, nil
}

func (manager *lroManager) GetOperation(ctx context.Context, in *longrunning.GetOperationRequest) (*longrunning.Operation, error) {
	name := in.Name
	manager.mu.Lock()
	defer manager.mu.Unlock()
	v, ok := manager.lros[name]
	if ok {
		return v, nil
	}
	return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Operation name (%s) does not exist", name))
}

func (manager *lroManager) DeleteOperation(ctx context.Context, in *longrunning.DeleteOperationRequest) (*empty.Empty, error) {
	name := in.Name
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if _, ok := manager.lros[name]; ok {
		delete(manager.lros, name)
		return &empty.Empty{}, nil
	}
	return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("Operation name (%s) does not exist", name))
}

func (manager *lroManager) CancelOperation(ctx context.Context, in *longrunning.CancelOperationRequest) (*empty.Empty, error) {
	manager.InsertOperation(ctx, &longrunning.Operation{
		Name: "123",
	})
	return &empty.Empty{}, status.Error(codes.Unimplemented, "CancelOperation is not implemented")
}
