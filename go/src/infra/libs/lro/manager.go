// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package lro implements a manager for longrunning.Operation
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

// Operation is used by Manager to hold extra metadata.
type Operation struct {
	op           *longrunning.Operation
	creationTime time.Time
	done         chan struct{}
}

// Manager atomically manages the Operations.
type Manager struct {
	mu sync.Mutex
	// Provide stubs for unimplemented methods
	longrunning.UnimplementedOperationsServer
	// Mapping of Operation name to Operation.
	operations map[string]*Operation
	// expiryStopper signals the expiration goroutine to terminate.
	expiryStopper chan struct{}
}

// NewManager returns a new Manager which must be closed after use.
func NewManager() *Manager {
	m := &Manager{
		operations:    make(map[string]*Operation),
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
	for iterations := 0; ; iterations++ {
		if iterations >= 5 {
			panic("Could not find a unique UUID for a new Operation")
		}
		name := uuid.New().String()
		if _, ok := m.operations[name]; ok {
			continue
		}
		m.operations[name] = &Operation{
			op: &longrunning.Operation{
				Name: name,
			},
			creationTime: time.Now(),
			done:         make(chan struct{}),
		}
		return proto.Clone(m.operations[name].op).(*longrunning.Operation)
	}
}

func (m *Manager) delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.operations[name]; !ok {
		return fmt.Errorf("delete: unkown name %s", name)
	}
	delete(m.operations, name)
	return nil
}

func (m *Manager) deleteExpiredOperations() {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Add(-24 * time.Hour)
	for name, op := range m.operations {
		if op.creationTime.Before(cutoff) {
			delete(m.operations, name)
		}
	}
}

// Update updates the given longrunning.Operation if managed.
func (m *Manager) Update(op *longrunning.Operation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	name := op.Name
	if _, ok := m.operations[name]; !ok {
		return fmt.Errorf("Update: unknown name %s", name)
	}
	if m.operations[name].op.Done {
		return fmt.Errorf("Update: name %s already done", name)
	}
	m.operations[name].op = proto.Clone(op).(*longrunning.Operation)

	// Close channel once operation is done.
	if op.Done {
		close(m.operations[name].done)
	}

	return nil
}

// GetOperation returns the longrunning.Operation if managed.
func (m *Manager) GetOperation(ctx context.Context, req *longrunning.GetOperationRequest) (*longrunning.Operation, error) {
	name := req.Name
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.operations[name]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("GetOperation: Operation name %s does not exist", name))
	}
	return v.op, nil
}

// DeleteOperation deletes the longrunning.Operation if managed.
func (m *Manager) DeleteOperation(ctx context.Context, req *longrunning.DeleteOperationRequest) (*empty.Empty, error) {
	name := req.Name
	if err := m.delete(name); err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("DeleteOperation: failed to delete Operation name %s, %s", name, err))
	}
	return &empty.Empty{}, nil
}

// WaitOperation returns once the longrunning.Operation is done or timeout.
func (m *Manager) WaitOperation(ctx context.Context, req *longrunning.WaitOperationRequest) (*longrunning.Operation, error) {
	name := req.Name

	// Check if the name exists.
	m.mu.Lock()
	v, ok := m.operations[name]
	if !ok {
		m.mu.Unlock()
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("WaitOperation: Operation name %s does not exist", name))
	}
	m.mu.Unlock()

	if req.Timeout != nil && req.Timeout.Seconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout.AsDuration())
		defer cancel()
	}

	// Wait until the operation is done or timeout.
	select {
	case <-v.done:
		return v.op, nil
	case <-ctx.Done():
		return nil, status.Error(codes.DeadlineExceeded, "WaitOperation: wait duration timed out")
	}
}
