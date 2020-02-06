// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command common-tls implements the shared high level test lab services (TLS) API.
// This depends on a separate implementation of the low level TLS wiring API.
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
	"google.golang.org/grpc"
)

var (
	port       = flag.Int("port", 0, "Port to listen to")
	wiringPort = flag.Int("wiring-port", 0, "Port for the TLS wiring service")
	sshKey     = flag.String("ssh-key", "/dev/null", "Path to SSH key for DUTs")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("common-tls: %s", err)
	}
}

func innerMain() error {
	flag.Parse()
	sshConfig, err := sshConfigWithAuth(*sshKey)
	if err != nil {
		return err
	}
	// TODO(ayatane): Handle if the wiring service connection drops.
	conn, err := grpc.Dial(fmt.Sprintf("127.0.0.1:%d", *wiringPort), grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer conn.Close()
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return err
	}
	s := newServer(conn, sshConfig)
	if err := s.Serve(l); err != nil {
		return err
	}
	return nil
}

func sshConfigWithAuth(keyfile string) (*ssh.ClientConfig, error) {
	key, err := ioutil.ReadFile(keyfile)
	if err != nil {
		return nil, fmt.Errorf("read ssh key: %s", err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("read ssh key %s: %s", keyfile, err)
	}
	return &ssh.ClientConfig{
		User: "chromeos-test",
		Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)},
		// We don't care about the host key for DUTs.
		// Attackers intercepting our connections to DUTs is not part
		// of our attack profile.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}, nil
}
