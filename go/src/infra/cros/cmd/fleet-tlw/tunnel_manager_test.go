// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
)

func ExamplenewTunnelManager() {
	const (
		remoteAddr     = "127.0.0.1:0"
		remoteHostAddr = "remoteHostname:22"
	)
	lnIP, lnPort := setupHTTPServer()
	sshConfig := setupAuth()
	tMgr := newTunnelManager()
	localAddr := net.JoinHostPort(lnIP, strconv.Itoa(lnPort))
	remoteHost, err := ssh.Dial("tcp", remoteHostAddr, sshConfig)
	if err != nil {
		panic(fmt.Sprintf("Error connecting to %s: %s", remoteHostAddr, err))
	}
	t, err := tMgr.Get(localAddr, remoteAddr, remoteHost)
	if err != nil {
		panic(fmt.Sprintf("Error setting up SSH tunnel: %s", err))
	}
	// Get address of the listener on the remoteHost and use it to send commands
	// over the created tunnel.
	listenAddr := t.RemoteAddr().(*net.TCPAddr)
	exposedIP := listenAddr.IP.String()
	exposedPort := strconv.Itoa(listenAddr.Port)
	fmt.Printf("Send commands to: %s", net.JoinHostPort(exposedIP, exposedPort))
	tMgr.Close()
}

func setupHTTPServer() (string, int) {
	s := http.Server{}
	http.HandleFunc("/foo", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "Hello World!\n")
	})
	// Use port "0" to request OS to assign an unused port number.
	ln, _ := net.Listen("tcp", ":0")
	go func() {
		s.Serve(ln)
	}()
	defer s.Shutdown(context.Background())
	// Return the listener's IP and port.
	lnAddr := ln.Addr().(*net.TCPAddr)
	return lnAddr.IP.String(), lnAddr.Port
}

func setupAuth() *ssh.ClientConfig {
	const privateKey = "private_key"
	// Create sshConfig using the provided SSH private key and ssh into the
	// given remote host.
	sshConfig := &ssh.ClientConfig{
		User:            "root",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	signer, err := ssh.ParsePrivateKey([]byte(privateKey))
	if err != nil {
		panic(fmt.Sprintf("Unable to parse ssh key: %s", err))
	}
	sshConfig.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	return sshConfig
}
