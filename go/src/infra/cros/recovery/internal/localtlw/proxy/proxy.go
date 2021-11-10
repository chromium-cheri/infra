// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package proxy provide temp solution to run  existion from local environment
// to execute recovery flows.
package proxy

import (
	// "fmt"
	"log"
	"net"
	"os/exec"
	"strconv"
)

var (
	// Come counter for now need to replace to random port.
	// TODO find the way.
	p = int(2200)
	// Pool all proxies used in app.
	pool = make(map[string]*proxy)
)

type proxy struct {
	requestHost string
	requestPort int
	host        string
	port        int
	cmd         *exec.Cmd
}

// Reuse existing proxy if needed or create new one.
func Get(host string, port int) *proxy {
	t, ok := pool[host]
	if !ok {
		//if os.Getenv("LABPACK_DIR") != ""
		p = p + 1
		t = &proxy{
			requestHost: host,
			requestPort: port,
			host:        "127.0.0.1",
			port:        p,
		}
		// t.cmd = exec.Command("ssh", "-L", fmt.Sprintf("%d:%s:%d", t.port, t.host, t.requestPort), fmt.Sprintf("root@%s", t.requestHost))
		// t.cmd.Start()
		log.Printf("Started local proxy %s:%d -> %s:%d.", t.host, t.port, t.requestHost, t.requestPort)
		go func() {
			// t.cmd.Wait()
		}()
		pool[t.requestHost] = t
	}
	return t
}

// Close the proxies pool
func ClosePool() {
	for _, p := range pool {
		p.close()
	}
}

func (t *proxy) close() {
	if err := t.cmd.Process.Kill(); err != nil {
		log.Printf("Closing proxy for %q:%d finished with error: %s", t.requestHost, t.requestPort, err)
	} else {
		log.Printf("Closing proxy for %q:%d:", t.requestHost, t.requestPort)
	}
}

func (t *proxy) Address() string {
	return net.JoinHostPort(t.host, strconv.Itoa(t.port))
}
