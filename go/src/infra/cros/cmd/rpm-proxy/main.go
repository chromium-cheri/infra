// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// rpm-proxy forwards RPM traffic.
package main

import (
	"errors"
	"flag"
	"io"
	"log"
	"net"
)

var (
	targetAddress = flag.String("target-address", "", "Address to forward traffic to")
	listenAddress = flag.String("address", "", "Address to listen to")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatal(err)
	}
}

func innerMain() error {
	flag.Parse()
	if *targetAddress == "" {
		return errors.New("Missing -target-address")
	}
	if *listenAddress == "" {
		return errors.New("Missing -address")
	}
	ln, err := net.Listen("tcp", *listenAddress)
	if err != nil {
		return err
	}
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %s", err)
			continue
		}
		go handleConnection(conn, *targetAddress)
	}
}

func handleConnection(c net.Conn, targetAddr string) {
	defer c.Close()
	c2, err := net.Dial("tcp", targetAddr)
	if err != nil {
		log.Printf("Error opening forwarding connection: %s", err)
		return
	}
	defer c2.Close()
	buf := make([]byte, 4096)
	_, err = io.CopyBuffer(c2, c, buf)
	if err != nil {
		log.Printf("Error opening forwarding connection: %s", err)
		return
	}
}
