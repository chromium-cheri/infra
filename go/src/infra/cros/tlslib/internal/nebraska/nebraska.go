// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package nebraska

import (
	"go.chromium.org/chromiumos/config/go/api/test/tls"
)

// Server represents a process of 'nebraska.py'.
type Server struct {
	Port int
}

// Start starts a nebraska instance.
func Start(gsPathPrefix string, payloads []*tls.FakeOmaha_Payload, payloadsAddr string) (*Server, error) {
	return &Server{}, nil
}

// Close terminate Server process and cleans up all temp dirs/files.
func (n *Server) Close() error {
	return nil
}
