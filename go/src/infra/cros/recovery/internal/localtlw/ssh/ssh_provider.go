// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ssh

import (
	"context"
)

// SSHProvider provide access to SSH client manager.
//
// Provider gives option to use pool or create new client always.
type SSHProvider interface {
	Get(ctx context.Context, addr string) (SSHClient, error)
	Close() error
	Config() Config
	SetUser(username string)
}

// Implementation of SSHProvider.
type sshProviderImpl struct {
	username string // overrides SSH config username
	config   Config
}

// NewProvider creates new provider for use.
//
//	clientConfig: SSH configuration to configure the new clients.
//	tlsConfig: Optional TLS configuration to establish SSH connections over TLS channel.
func NewProvider(config Config) SSHProvider {
	return &sshProviderImpl{
		config: config,
	}
}

// Get provides SSH client for requested host.
func (c *sshProviderImpl) Get(ctx context.Context, addr string) (SSHClient, error) {
	return NewClient(ctx, addr, c.username, c.config)
}

// Close closing used resource of the provider.
func (c *sshProviderImpl) Close() error {
	return nil
}

func (c *sshProviderImpl) Config() Config {
	return c.config
}

func (c *sshProviderImpl) SetUser(username string) {
	c.username = username
}
