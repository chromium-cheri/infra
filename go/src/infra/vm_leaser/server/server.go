// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"

	pb "infra/vm_leaser/api"
)

// Prove that Server implements pb.DeviceLeaseServiceServer by instantiating a Server
var _ pb.DeviceLeaseServiceServer = (*Server)(nil)

// Server is a struct implements the pb.DeviceLeaseServiceServer
type Server struct {
	pb.UnimplementedDeviceLeaseServiceServer
}

// NewServer returns a new Server
func NewServer() *Server {
	return &Server{}
}

// LeaseDevice leases a VM defined by LeaseDeviceRequest
func (s *Server) LeaseDevice(ctx context.Context, r *pb.LeaseDeviceRequest) (*pb.LeaseDeviceResponse, error) {
	log.Println("[server:LeaseDevice] Started")
	if ctx.Err() == context.Canceled {
		return &pb.LeaseDeviceResponse{}, fmt.Errorf("client cancelled: abandoning")
	}

	return &pb.LeaseDeviceResponse{
		LeaseId: "Test ID",
	}, nil
}

// ExtendLease extends a VM lease
func (s *Server) ExtendLease(ctx context.Context, r *pb.ExtendLeaseRequest) (*pb.ExtendLeaseResponse, error) {
	log.Println("[server:ExtendLease] Started")
	if ctx.Err() == context.Canceled {
		return &pb.ExtendLeaseResponse{}, fmt.Errorf("client cancelled: abandoning")
	}

	return &pb.ExtendLeaseResponse{}, nil
}

// ReleaseDevice releases a VM lease
func (s *Server) ReleaseDevice(ctx context.Context, r *pb.ReleaseDeviceRequest) (*pb.ReleaseDeviceResponse, error) {
	log.Println("[server:ReleaseDevice] Started")
	if ctx.Err() == context.Canceled {
		return &pb.ReleaseDeviceResponse{}, fmt.Errorf("client cancelled: abandoning")
	}

	return &pb.ReleaseDeviceResponse{}, nil
}
