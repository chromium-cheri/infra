// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"log"

	"go.chromium.org/chromiumos/config/go/test/api"
)

type Server struct {
	logger *log.Logger
}

// NewServer creates a new server to handle ants-publish requests.
func NewServer(ctx context.Context, logger *log.Logger) *Server {
	return &Server{
		logger: logger,
	}
}

// Start is called by TestRunner before cros-test
func (s *Server) Start(ctx context.Context, req *api.GenericStartRequest) (*api.GenericStartResponse, error) {
	log.Println("Received start request.")
	return &api.GenericStartResponse{}, nil
}

// Run is called by TestRunner after calling Start, but before cros-test
func (s *Server) Run(ctx context.Context, _ *api.GenericRunRequest) (*api.GenericRunResponse, error) {
	return &api.GenericRunResponse{}, nil
}

// Stop is called by TestRunner after cros-test
func (s *Server) Stop(ctx context.Context, _ *api.GenericStopRequest) (*api.GenericStopResponse, error) {
	log.Println("Received stop request.")
	return &api.GenericStopResponse{}, nil
}
