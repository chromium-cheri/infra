// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"net"
	"time"

	"gopkg.in/natefinch/npipe.v2"
)

// Currently, read timeout is not working on Windows. It causes messages to be
// lost.
const DefaultReadTimeout time.Duration = 0

type NamedPipeServer struct {
	namedPipeServerBase

	Address string // The address of the Windows socket to create
}

func (s *NamedPipeServer) String() string {
	return fmt.Sprintf("NamedPipeServer[%s]", s.Address)
}

// Wrapper around the "unix"-type Listener that cleans up the named pipe on creation and 'Close()'
type selfCleaningUNIXListener struct {
	path     string
	listener net.Listener
}

// OS-specific override to create a UNIX named socket listener
func (s *NamedPipeServer) createListener() (net.Listener, error) {
	self.Debugln("Creating Windows server socket Listener at:", s.Address)
	return npipe.Listen(self.Address)
}
