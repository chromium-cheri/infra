// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package proxy provide temp solution to run  existion from local environment
// to execute recovery flows.
package localproxy

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"
	"syscall"
	"time"
)

var (
	// Pool all proxies used in app.
	pool = make(map[string]*proxy)
)

type proxy struct {
	requestHost string
	port        int
	cmd         *exec.Cmd
}

// Reuse existing proxy if needed or create new one.
func get(ctx context.Context, host string, port int) *proxy {
	t, ok := pool[host]
	if !ok {
		t = &proxy{
			requestHost: host,
			port:        port,
		}
		t.cmd = exec.CommandContext(ctx, "ssh", "-f", "-N", "-L", fmt.Sprintf("%d:127.0.0.1:22", t.port), fmt.Sprintf("root@%s", t.requestHost))
		t.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		stderr, err := t.cmd.StderrPipe()
		if err != nil {
			log.Fatal(err)
		}
		if err := t.cmd.Start(); err != nil {
			fmt.Printf("Fail to starte proxy: %s\n", err)
		}
		go func() {
			slurp, _ := io.ReadAll(stderr)
			fmt.Printf("Logs for proxy: %s\n", slurp)
			err := t.cmd.Wait()
			if err != nil {
				fmt.Printf("Proxy %q finished with error: %s\n", t.address(), err)
			} else {
				fmt.Printf("Proxy %q finished\n", t.address())
			}
		}()
		time.Sleep(time.Second)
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
	if err := syscall.Kill(-t.cmd.Process.Pid, syscall.SIGKILL); err != nil {
		log.Printf("Closing proxy for %q finished with error: %s\n", t.address(), err)
	} else {
		log.Printf("Closing proxy for %q:\n", t.address())
	}
}

func (t *proxy) address() string {
	return fmt.Sprintf("127.0.0.1:%d", t.port)
}

// Port provides proxy port information.
func (t *proxy) Port() int {
	return t.port
}
