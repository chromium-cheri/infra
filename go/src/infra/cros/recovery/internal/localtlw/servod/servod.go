// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package servod provides functions to manage connection and communication with servod daemon on servo-host.
package servod

import (
	"context"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	xmlrpc_value "go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"infra/cros/recovery/internal/localtlw/ssh"
	"infra/cros/recovery/internal/localtlw/xmlrpc"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

const (
	// Attempts count to start servod daemon.
	startServodAttempts = 3
	// Waiting 60 seconds when starting servod daemon.
	startServodTimeout = 60
	// Waiting 3 seconds when stoping servod daemon.
	stopServodTimeout = 3
)

// status of servod daemon on servo-host.
type status string

const (
	servodUndefined  status = "UNDEFINED"
	servodRunning    status = "RUNNING"
	servodStopping   status = "STOPPING"
	servodNotRunning status = "NOT_RUNNING"
)

// servod holds information to manage servod daemon status.
type servod struct {
	host      string
	port      int32
	getParams func() ([]string, error)
	proxy     *proxy
}

// Prepare prepares servod before call it to run commands.
// If servod is running: do nothing.
// If servod is not running: start servod.
func (s *servod) Prepare(pool *sshpool.Pool) error {
	for a := 0; a < startServodAttempts; a++ {
		status, err := s.getStatus(pool)
		if err != nil {
			return errors.Annotate(err, "prepare servod").Err()
		}
		switch status {
		case servodNotRunning:
			err = s.start(pool)
			if err != nil {
				return errors.Annotate(err, "prepare servod").Err()
			}
		case servodRunning:
			return nil
		}
	}
	return errors.Reason("prepare servod %s: fail to start", s.host).Err()
}

// getStatus return status of servod daemon on the servo-host.
func (s *servod) getStatus(pool *sshpool.Pool) (status, error) {
	cmd := exec.Command("status", "servod", fmt.Sprintf("PORT=%d", s.port)).String()
	r := ssh.Run(pool, s.host, cmd)
	if r.ExitCode == 0 {
		if strings.Contains(strings.ToLower(r.Stdout), "start/running") {
			return servodRunning, nil
		} else if strings.Contains(strings.ToLower(r.Stdout), "stop/waiting") {
			return servodStopping, nil
		}
	} else if strings.Contains(strings.ToLower(r.Stderr), "unknown instance") {
		return servodNotRunning, nil
	}
	log.Printf("Status check: %s", r.Stderr)
	return servodUndefined, errors.Reason("servo status %q: fail to check status", s.host).Err()
}

// start starts servod daemon on servo-host.
func (s *servod) start(pool *sshpool.Pool) error {
	params, err := s.getParams()
	if err != nil {
		return errors.Annotate(err, "start servod").Err()
	}
	cmd := strings.Join(append([]string{"start", "servod"}, params...), " ")
	r := ssh.Run(pool, s.host, cmd)
	if r.ExitCode != 0 {
		return errors.Reason("start servod: %s", r.Stderr).Err()
	}
	// Waiting to start servod.
	// TODO(otabek@): Replace to use servod tool to wait servod start.
	time.Sleep(startServodTimeout * time.Second)
	return nil
}

// Stop stops servod daemon on servo-host.
func (s *servod) Stop(pool *sshpool.Pool) error {
	cmd := exec.Command("stop", "servod", fmt.Sprintf("PORT=%d", s.port)).String()
	r := ssh.Run(pool, s.host, cmd)

	if r.ExitCode != 0 {
		log.Printf("stop servod: %s", r.Stderr)
		return errors.Reason("stop servod: %s", r.Stderr).Err()
	} else {
		// Wait to tair down the servod.
		time.Sleep(stopServodTimeout * time.Second)
	}
	return nil
}

// Call performs execution commands by servod daemon by XMLRPC connection.
func (s *servod) Call(ctx context.Context, pool *sshpool.Pool, req *tlw.CallServodRequest) (r *tlw.CallServodResponse, err error) {
	if s.proxy == nil {
		p, err := newProxy(pool, s.host, s.port)
		if err != nil {
			return nil, errors.Annotate(err, "call servod").Err()
		}
		s.proxy = p
	}
	newAddr := s.proxy.LocalAddr()
	host, portString, err := net.SplitHostPort(newAddr)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
	}
	port, err := strconv.ParseInt(portString, 10, 32)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
	}
	c := xmlrpc.New(host, int(port))
	var args []interface{}
	for _, ra := range req.Args {
		args = append(args, ra)
	}
	method := string(req.Method)
	call := xmlrpc.NewCall(method, args...)
	val := &xmlrpc_value.Value{}
	err = c.Run(ctx, call, val)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q: %s", newAddr, method).Err()
	}
	return &tlw.CallServodResponse{
		Value: val,
		Fault: false,
	}, nil
}

// Close closes using resource.
func (s *servod) Close() error {
	if s.proxy != nil {
		if err := s.proxy.Close(); err != nil {
			return errors.Annotate(err, "close servod").Err()
		}
	}
	return nil
}
