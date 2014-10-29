// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build darwin dragonfly freebsd linux netbsd openbsd

package main

import (
	"flag"

	"infra/logdog/core/butler/streamserver"
)

// Adds a command-line flag for the default stream server (UNIX named pipe). 'def' is the
// default value.
func addDefaultStreamServerFlag(f *flag.FlagSet, v *string, def string) {
	f.StringVar(v, "streamserver-path", "", "The path of the named pipe (UNIX named socket) to serve on.")
}

// Create a POSIX (UNIX named pipe) stream server
func createStreamServer(path string) streamserver.StreamServer {
	config := streamserver.Config{
		Path: path,
	}
	return streamserver.NewStreamServer("local", config)
}
