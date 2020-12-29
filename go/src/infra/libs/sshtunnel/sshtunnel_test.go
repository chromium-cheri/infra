// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sshtunnel

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"golang.org/x/crypto/ssh"
)

func ExampleNewTunnel() {
	const (
		remoteAddr     = "127.0.0.1:0"
		remoteHostAddr = "remoteHostname:22"
	)
	// Setup an HTTP server.
	s := http.Server{}
	http.HandleFunc("/foo", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Hello World!\n")
	})
	defer s.Shutdown(context.Background())
	// Use port "0" to request the OS to assign an unused port number and serve
	// the HTTP server on that port.
	ln, _ := net.Listen("tcp", ":0")
	go func() {
		s.Serve(ln)
	}()
	// Get the listener's address.
	localAddr := ln.Addr().String()
	// Create the SSH client.
	client, err := ssh.Dial("tcp", remoteHostAddr, &ssh.ClientConfig{})
	if err != nil {
		panic(fmt.Sprintf("Error connecting to %s: %s", remoteHostAddr, err))
	}
	defer client.Close()
	// Create the SSH tunnel.
	t, err := NewTunnel(localAddr, remoteAddr, client)
	if err != nil {
		panic(fmt.Sprintf("Error setting up SSH tunnel: %s", err))
	}
	// Get address of the listener on the client.
	lnAddr := t.RemoteAddr()
	// Send commands over the created tunnel.
	cs, err := client.NewSession()
	err = cs.Run(fmt.Sprintf("curl %s/foo", lnAddr.String()))
	cs.Close()
	// Close the tunnel once done.
	t.Close()
}
