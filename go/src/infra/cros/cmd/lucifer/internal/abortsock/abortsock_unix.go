// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows

package abortsock

import (
	"fmt"
	"net"
)

// The limit for a socket path on Linux is 108 characters including
// a null terminator.
const socketPathLimit = 107

// Open opens and returns an AbortSock.
// Make sure to defer Close on it.
func Open(path string) (*AbortSock, error) {
	if length := len(path); length > socketPathLimit {
		// We check the length of the socket path early, before attempting to listen on the
		// socket path, in order to surface an informative and predictable error message
		// when we are given that's too long.
		return nil, fmt.Errorf("path %q is too long (%d > %d)", path, length, socketPathLimit)
	}
	c, err := net.ListenPacket("unixgram", path)
	if err != nil {
		return nil, err
	}
	return &AbortSock{Path: path, PacketConn: c}, nil
}

// Abort sends an abort datagram to the socket at the given path.
func Abort(path string) error {
	if length := len(path); length > socketPathLimit {
		// We check the length of the socket path early, before attempting to listen on the
		// socket path, in order to surface an informative and predictable error message
		// when we are given that's too long.
		return fmt.Errorf("path %q is too long (%d > %d)", path, length, socketPathLimit)
	}
	c, err := net.Dial("unixgram", path)
	if err != nil {
		return err
	}
	// The value sent does not matter.
	b := []byte("abort")
	_, err = c.Write(b)
	return err
}
