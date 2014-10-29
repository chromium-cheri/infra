// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package streamserver

import (
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"testing"
)

type posixNamedPipeTester struct{}

// Decorates a test function with a NamedPipeServer serving from a temporary path.
func (*posixNamedPipeTester) withServer(f func(i *namedPipeTestInstance)) func() {
	return func() {
		// Create a temporary testing directory.
		tempdir, err := ioutil.TempDir(os.TempDir(), "npipe_posix_test")
		if err != nil {
			panic("Failed to create testing temporary directory.")
		}
		defer func() {
			// Cleanup the temporary directory.
			os.RemoveAll(tempdir)
		}()

		s := &NamedPipeServer{
			Path: filepath.Join(tempdir, "butler.sock"),
		}
		inst := &namedPipeTestInstance{
			S: s,
			connect: func() io.WriteCloser {
				conn, err := net.Dial("unix", s.Path)
				if err != nil {
					panic(fmt.Sprintf("Failed to connect to server: %s", err))
				}
				return conn
			},
		}

		// Execute the function using this valid server!
		f(inst)
	}
}

func TestNamedPipeServer(t *testing.T) {
	testNamedPipeServer(t, new(posixNamedPipeTester))
}
