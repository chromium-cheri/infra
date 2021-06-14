// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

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
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

type ServodStatus string

const (
	ServodStatusUndefined  ServodStatus = "UNDEFINED"
	ServodStatusRunning    ServodStatus = "RUNNING"
	ServodStatusStopping   ServodStatus = "STOPPING"
	ServodStatusNotRunning ServodStatus = "NOT_RUNNING"
)

type servod struct {
	host      string
	port      int32
	getParams func() ([]string, error)
	proxy     *proxy
}

// Close closes using resource.
func (s *servod) Close() error {
	if s.proxy != nil {
		if err := s.proxy.Close(); err != nil {
			return errors.Annotate(err, "close servod").Err()
		}
		s.proxy = nil
	}
	return nil
}

func (s *servod) Prepare(pool *sshpool.Pool) error {
	for a := 0; a < 3; a++ {
		status, err := s.getStatus(pool)
		if err != nil {
			return errors.Annotate(err, "prepare servod").Err()
		}
		switch status {
		case ServodStatusNotRunning:
			err = s.start(pool)
			if err != nil {
				return errors.Annotate(err, "prepare servod").Err()
			}
		case ServodStatusStopping:
			// Wait 3 seconds to fully stop the servod
			time.Sleep(3 * time.Second)
		case ServodStatusRunning:
			return nil
		}
	}
	return errors.Reason("start servod %s: fail to start", s.host).Err()
}

func (s *servod) getStatus(pool *sshpool.Pool) (ServodStatus, error) {
	cmd := exec.Command("status", "servod", fmt.Sprintf("PORT=%d", s.port)).String()
	r := ssh.Run(pool, s.host, cmd)
	if r.ExitCode == 0 {
		if strings.Contains(r.Stdout, "start/running") {
			return ServodStatusRunning, nil
		} else if strings.Contains(r.Stdout, "stop/waiting") {
			return ServodStatusStopping, nil
		}
	} else if strings.Contains(r.Stderr, "Unknown instance") {
		return ServodStatusNotRunning, nil
	}
	log.Printf("Status check: %s", r.Stderr)
	return ServodStatusUndefined, errors.Reason("servo status %q: fail to check status", s.host).Err()
}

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
	// Wait 60 seconds to start servod.
	time.Sleep(60 * time.Second)
	return nil
}

func (s *servod) Stop(pool *sshpool.Pool) error {
	cmd := exec.Command("stop", "servod", fmt.Sprintf("PORT=%d", s.port)).String()
	r := ssh.Run(pool, s.host, cmd)

	if r.ExitCode != 0 {
		log.Printf("stop servod: %s", r.Stderr)
		return errors.Reason("stop servod: %s", r.Stderr).Err()
	} else {
		// Wait 3 seconds to tair down the servod.
		time.Sleep(3 * time.Second)
	}
	return nil
}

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
	args, err := xmlrpc.UnpackXMLRPCValues(req.Args...)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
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
