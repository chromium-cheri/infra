// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package proxy

import (
	"fmt"
	"log"
	"net"
	// "os"
	"os/exec"
	"strconv"
)

// Come counter for now need to replace to random port.
// TODO find the way.
var p = int(2290)

type proxy struct {
	requestHost string
	requestPort int
	host        string
	port        int
	cmd         *exec.Cmd
	c           chan error
}

func New(host string, port int) *proxy {
	//if os.Getenv("LABPACK_DIR") != ""
	p = p + 1
	t := &proxy{
		requestHost: host,
		requestPort: port,
		host:        "127.0.0.1",
		port:        p,
		c:           make(chan error, 1),
	}
	t.cmd = exec.Command("ssh", "-L", fmt.Sprintf("%d:%s:%d", t.port, t.host, t.requestPort), fmt.Sprintf("root@%s", t.requestHost))
	t.cmd.Start()
	log.Printf("Started local proxy %s:%d -> %s:%d.", t.host, t.port, t.requestHost, t.requestPort)
	go func() {
		t.c <- t.cmd.Wait()
	}()
	return t
}

func (t *proxy) Close() {
	if err := t.cmd.Process.Kill(); err != nil {
		log.Printf("Closing proxy for %q:%d finished with error: %s", t.requestHost, t.requestPort, err)
	} else {
		log.Printf("Closing proxy for %q:%d:", t.requestHost, t.requestPort)
	}
}

func (t *proxy) Address() string {
	return net.JoinHostPort(t.host, strconv.Itoa(t.port))
}
