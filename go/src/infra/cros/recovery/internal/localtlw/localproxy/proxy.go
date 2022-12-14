// Copyright 2021 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package localproxy provides a temp solution to run shell commands from local
// environment remotely to execute recovery flows.
package localproxy

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"time"
)

// TODO(otabek): move to mallet to server proxies per requests.

var (
	// Pool all proxies used in app.
	proxyPool = make(map[string]*proxy)
	proxyCtx  = make(map[string]context.Context)
)

// Proxy holds info for active running ssh proxy for requested host.
type proxy struct {
	host     string
	hostPort int
	jumpHost string
	cmd      *exec.Cmd
}

// newProxy creates if not exist or returns existing proxy from pool.
func newProxy(ctx context.Context, host string, hostPort int, jumpHost string) *proxy {
	p, ok := proxyPool[host]
	if !ok {
		p = &proxy{
			host:     host,
			hostPort: hostPort,
			jumpHost: jumpHost,
		}
		if jumpHost == "localhost" {
			// Ex.: the ssh forwarding command will look like this:
			// "ssh ... -L 127.0.0.1:hostPort:localhost:22 root@host"
			p.cmd = exec.CommandContext(ctx, "ssh", "-f", "-N",
				"-o", "UserKnownHostsFile=/dev/null",
				"-o", "StrictHostKeyChecking=no", "-L",
				fmt.Sprintf("127.0.0.1:%d:localhost:22", p.hostPort),
				fmt.Sprintf("root@%s", p.host))
		} else {
			// Ex.: the ssh forwarding command will look like this:
			// "ssh ... -L hostPort:host:22 root@jumpHost"
			p.cmd = exec.CommandContext(ctx, "ssh", "-f", "-N",
				"-o", "UserKnownHostsFile=/dev/null",
				"-o", "StrictHostKeyChecking=no", "-L",
				fmt.Sprintf("%d:%s:22", p.hostPort, p.host),
				fmt.Sprintf("root@%s", p.jumpHost))
		}
		initSystemProcAttr(p)
		stderr, err := p.cmd.StderrPipe()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("---> ssh forwarding for %s with: %v", p.host, p.cmd.Args)
		if err := p.cmd.Start(); err != nil {
			fmt.Printf("Fail to starte proxy: %s\n", err)
		}
		go func() {
			slurp, _ := io.ReadAll(stderr)
			fmt.Printf("Logs for %q proxy: %s\n", p.host, slurp)
			err := p.cmd.Wait()
			if err != nil {
				fmt.Printf("Proxy %q for %q finished with error: %s\n", p.address(), p.host, err)
			} else {
				fmt.Printf("Proxy %q for %q finished\n", p.address(), p.host)
			}
		}()
		time.Sleep(time.Second)
		proxyPool[p.host] = p
		proxyCtx[p.host] = ctx
	}
	return p
}

// Refresh starts a new proxy session to host using the cached context.
func Refresh(host string) {
	p, ok := proxyPool[host]
	if ok {
		port := p.hostPort
		jump := p.jumpHost
		closeProxy(p)
		delete(proxyPool, host)
		proxyPool[host] = newProxy(proxyCtx[host], host, port, jump)
	}
}

// ClosePool closes the proxyPool.
func ClosePool() {
	for h, p := range proxyPool {
		closeProxy(p)
		delete(proxyPool, h)
	}
}

func (p *proxy) address() string {
	return fmt.Sprintf("root@127.0.0.1:%d", p.hostPort)
}

// Port provides proxy port information.
func (p *proxy) Port() int {
	return p.hostPort
}
