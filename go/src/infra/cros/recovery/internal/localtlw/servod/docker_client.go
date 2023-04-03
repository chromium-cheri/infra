// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servod

import (
	"context"
	"fmt"
	"io"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/docker"
	"infra/cros/recovery/internal/localtlw/ssh"
	"infra/cros/recovery/internal/log"
)

// NewLocalDockerClient creates a default docker client for local(same) host.
// The client is allowed to use docker socket and connect default TCP.
func NewLocalDockerClient(ctx context.Context) (docker.Client, error) {
	d, err := docker.NewClient(ctx, "", true)
	return d, errors.Annotate(err, "new local docker client").Err()
}

// NewRemoteDockerClient creates client which will talk with remove docker TCP instance.
// The client is not use docker socket as the file is remote.
func NewRemoteDockerClient(ctx context.Context, sshClient ssh.SSHClient) (d docker.Client, closer func() error, err error) {
	var closers []io.Closer
	closer = func() error {
		// Always revers as defer works by LIFO.
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i].Close()
		}
		return nil
	}
	remoteAddr := fmt.Sprintf(remoteAddrFmt, docker.DockerTcpPort)
	proxy, err := sshClient.ForwardLocalToRemote(localAddr, remoteAddr, func(fErr error) {
		log.Debugf(ctx, "Fail at forwarder: %s", fErr)
	})
	if err != nil {
		return d, closer, errors.Annotate(err, "call servod labstation 2").Err()
	}
	closers = append(closers, proxy)
	newAddr := proxy.LocalAddr().String()
	d, err = docker.NewClient(ctx, newAddr, false)
	return d, closer, errors.Annotate(err, "new remote docker client").Err()
}
