// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build darwin linux

package event

import (
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

// Forwarder encapsulates cleanup for ForwardAbortSignal.
type Forwarder struct {
	c chan<- os.Signal
}

// Close cleans up signal forwarding stuff.  Subsequent calls do
// nothing.
func (f *Forwarder) Close() {
	if f.c == nil {
		return
	}
	signal.Stop(f.c)
	close(f.c)
	f.c = nil
}

// CallOnAbort catches termination signals and calls the provided function.
//
// This function spawns a goroutine and modifies the process signal handlers.
// Both of these are cleaned up when the returned Forwarder is closed.
func CallOnAbort(abort func()) *Forwarder {
	c := make(chan os.Signal, 1)
	signal.Notify(c, unix.SIGTERM, unix.SIGINT)
	go listenAndCall(c, abort)
	return &Forwarder{c: c}
}

// listenAndCall calls the provided function when signals are
// received.  This function is intended to be used as a goroutine for
// handling signals.  This function returns when the channel is
// closed.
func listenAndCall(c <-chan os.Signal, abort func()) {
	for range c {
		abort()
	}
}
