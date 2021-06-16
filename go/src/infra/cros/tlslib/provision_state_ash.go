// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlslib

import (
	"context"
	"fmt"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

const (
	lacrosRootComponentPath = "/var/lib/imageloader/lacros"
	pageSize                = 4096
)

type lacrosMetadata struct {
	Content struct {
		Version string `json:"version"`
	} `json:"content"`
}

type provisionAshState struct {
	s                   *Server
	c                   *ssh.Client
	dutName             string
	gsPathPrefix        string
	lacrosComponentPath string
	lacrosImagePath     string
	lacrosTablePath     string
}

func newProvisionAshState(s *Server, req *tls.ProvisionAshRequest) (*provisionAshState, error) {
	p := &provisionAshState{
		s:       s,
		dutName: req.Name,
	}

	return p, nil
}

func (p *provisionLacrosState) connect(ctx context.Context, addr string) (func(), error) {
	c, err := p.s.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: DUT unreachable, %s", err)
	}

	p.c = c
	disconnect := func() {
		p.s.clientPool.Put(addr, p.c)
	}
	return disconnect, nil
}

func (p *provisionAshState) provisionAsh(ctx context.Context) error {
	hash, err := runCmdOutput(c, "cat /etc/lsb-release")
	fmt.Println(hash)
	return nil
}
