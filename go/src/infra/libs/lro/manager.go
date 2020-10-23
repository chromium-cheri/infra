// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package lro provides a manager in to help create/update/delete
// longrunning.Operations atomically.
package lro

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/empty"
	"github.com/google/uuid"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// operation is used by Manager to hold extra metadata.
type operation struct {
	op           *longrunning.Operation
	creationTime time.Time
}

// Manager atomically manages the operations.
type Manager struct {
	mu sync.Mutex
	// Provide stubs for unimplemented methods
	longrunning.UnimplementedOperationsServer
	// Mapping of operation name to operation.
	operations map[string]*operation
	// expiryStopper signals the expiration goroutine to terminate.
	expiryStopper chan struct{}
}

// New returns a new Manager which must be closed after use.
func New() *Manager {
	m := &Manager{
		operations:    make(map[string]*operation),
		expiryStopper: make(chan struct{}),
	}
	go func() {
		for {
			select {
			case <-m.expiryStopper:
				return
			case <-time.After(time.Hour):
				m.deleteExpiredOperations()
			}
		}
	}()
	return m
}

// Close will close the Manager.
func (m *Manager) Close() {
	close(m.expiryStopper)
}

// NewOperation returns a copy of a new longrunning.Operation managed by Manager.
func (m *Manager) NewOperation() *longrunning.Operation {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Loop few times until a unique UUID is created.
	name := "operations/" + uuid.New().String()
	if _, ok := m.operations[name]; ok {
		panic("Could not find a unique UUID for a new Operation")
	}
	m.operations[name] = &operation{
		op: &longrunning.Operation{
			Name: name,
		},
		creationTime: time.Now(),
	}
	return proto.Clone(m.operations[name].op).(*longrunning.Operation)
}

func (m *Manager) delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.operations[name]; !ok {
		return fmt.Errorf("lro delete: unkown name %s", name)
	}
	delete(m.operations, name)
	return nil
}

func (m *Manager) deleteExpiredOperations() {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Add(-24 * time.Hour)
	for name, operation := range m.operations {
		if operation.op.Done && operation.creationTime.Before(cutoff) {
			delete(m.operations, name)
		}
	}
}

// SetResult sets the operation with name to done with Operation response.
func (m *Manager) SetResult(name string, result *longrunning.Operation_Response) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.operations[name]; !ok {
		return fmt.Errorf("lro SetResponse: unknown name %s", name)
	}
	m.operations[name].op.Done = true
	m.operations[name].op.Result = result
	return nil
}

// SetError sets the operation with name to done with Operation error.
func (m *Manager) SetError(name string, err *longrunning.Operation_Error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.operations[name]; !ok {
		return fmt.Errorf("lroManager setError: unknown name %s", name)
	}
	m.operations[name].op.Done = true
	m.operations[name].op.Result = err
	return nil
}

// GetOperation returns the longrunning.Operation if managed.
func (m *Manager) GetOperation(ctx context.Context, req *longrunning.GetOperationRequest) (*longrunning.Operation, error) {
	name := req.Name
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.operations[name]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("lro GetOperation: Operation name %s does not exist", name))
	}
	return v.op, nil
}

// DeleteOperation deletes the longrunning.Operation if managed.
func (m *Manager) DeleteOperation(ctx context.Context, req *longrunning.DeleteOperationRequest) (*empty.Empty, error) {
	name := req.Name
	if err := m.delete(name); err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("lro DeleteOperation: failed to delete Operation name %s, %s", name, err))
	}
	return &empty.Empty{}, nil
}
