// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build windows

package main

import (
	"flag"

	"infra/logdog/core/butler/streamserver"
)

// Adds a command-line flag for the default stream server (UNIX named pipe). 'def' is the
// default value.
func addDefaultStreamServerFlag(f *flag.FlagSet, v *string, def string) {
	f.StringVar(v, "streamserver-path", "", `The address of the Windows named pipe to serve on (e.g., \\.\pipe\butler.)`)
}

// Create a POSIX (UNIX named pipe) stream server
func createStreamServer(address string) streamserver.StreamServer {
	config := streamserver.Config{
		Address: address,
	}
	return streamserver.NewStreamServer("local", config)
}
