// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/golang/protobuf/ptypes/empty"
	"github.com/google/uuid"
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

func (m *lroManager) newOperation() *longrunning.Operation {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Loop until a unique UUID is created.
	for {
		name := uuid.New().String()
		if _, ok := m.lros[name]; !ok {
			op := &longrunning.Operation{
				Name: name,
			}
			m.lros[name] = op
			return op
		}
	}
}

func (m *lroManager) ListOperations(ctx context.Context, in *longrunning.ListOperationsRequest) (*longrunning.ListOperationsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "Listoperations is not implemented")
}

func (m *lroManager) GetOperation(ctx context.Context, in *longrunning.GetOperationRequest) (*longrunning.Operation, error) {
	name := in.Name
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.lros[name]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("GetOperation: Operation name %#v does not exist", name))
	}
	return v, nil
}

func (m *lroManager) DeleteOperation(ctx context.Context, in *longrunning.DeleteOperationRequest) (*empty.Empty, error) {
	name := in.Name
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.lros[name]; !ok {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("DeleteOperation: Operation name %#v does not exist", name))
	}
	delete(m.lros, name)
	return &empty.Empty{}, nil
}

func (m *lroManager) CancelOperation(ctx context.Context, in *longrunning.CancelOperationRequest) (*empty.Empty, error) {
	return &empty.Empty{}, status.Error(codes.Unimplemented, "CancelOperation is not implemented")
}
