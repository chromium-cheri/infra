// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build darwin dragonfly freebsd linux netbsd openbsd

package streamserver

import (
	"net"
	"os"
	"time"

	"github.com/golang/glog"
)

const DefaultReadTimeout time.Duration = (time.Duration(1) * time.Second)

type Config struct {
	Path string // The path on the filesystem of the UNIX domain named socket
}

// Wrapper around the "unix"-type Listener that cleans up the named pipe on creation and 'Close()'
type selfCleaningUNIXListener struct {
	path     string
	listener net.Listener
}

// OS-specific override to create a UNIX named socket listener
func (self *nPipeStreamServer) createListener() (net.Listener, error) {
	glog.V(1).Infoln("Creating UNIX server socket Listener at:", self.config.Path)
	return newSelfCleaningUNIXListener(self.config.Path)
}

//
// selfCleaningUNIXListener
//

func newSelfCleaningUNIXListener(path string) (net.Listener, error) {
	// Cleanup any previous entry
	os.Remove(path)

	// Create a UNIX listener
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}

	l := selfCleaningUNIXListener{
		path:     path,
		listener: listener,
	}
	return &l, nil
}

// Implements net.Listner.Accept
func (l *selfCleaningUNIXListener) Accept() (c net.Conn, err error) {
	return l.listener.Accept()
}

// Implements net.Listener.Close
func (l *selfCleaningUNIXListener) Close() error {
	if err := l.listener.Close(); err != nil {
		return err
	}

	os.Remove(l.path)
	return nil
}

// Implements net.Listener.Addr
func (l *selfCleaningUNIXListener) Addr() net.Addr {
	return l.listener.Addr()
}
