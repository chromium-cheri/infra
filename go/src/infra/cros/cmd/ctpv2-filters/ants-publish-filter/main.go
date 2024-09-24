// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"flag"
	"log"
	"os"

	"go.chromium.org/chromiumos/config/go/test/api"
	server "go.chromium.org/chromiumos/test/ctpv2/common/server_template"
)

type ANTSPublishUpdater struct {
	// //  Required Metadata information
	// InvocationID     string
	// ParentWorkUnitID string

	//  P0 Metadata
	// AccountID string

	// //  P1 Metadata
	// LogsURL string
	// Board   string
	// Model   string
}

func (apu *ANTSPublishUpdater) executor(req *api.InternalTestplan, log *log.Logger) (*api.InternalTestplan, error) {
	return req, nil
}

func main() {
	publishRequestUpdater := &ANTSPublishUpdater{}

	//  Hello!
	fs := flag.NewFlagSet("Run ants publish filter", flag.ExitOnError)

	//  Do we have any cli options to handle?

	//  Start the server
	err := server.ServerWithFlagSet(fs, publishRequestUpdater.executor, "response-updater")
	if err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}
