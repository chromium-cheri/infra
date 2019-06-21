// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command drone-agent is the client that talks to the drone queen
// service to provide Swarming bots for running tasks against test
// devices.  See the README.
package main

import (
	"context"
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

const drainingFilePath = "/var/spool/drone-agent-draining"

func main() {
	ctx := context.Background()
	ctx = notifySIGTERM(ctx)
	ctx = notifyDraining(ctx, drainingFilePath)
	var a agent
	a.run(ctx)
}

// notifySIGTERM returns a context which is canceled when SIGTERM is
// received.
func notifySIGTERM(ctx context.Context) context.Context {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, unix.SIGTERM)
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-ch:
			cancel()
		}
	}()
	return ctx
}
