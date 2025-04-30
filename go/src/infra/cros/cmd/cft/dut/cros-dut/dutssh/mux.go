// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dutssh

import (
	"context"

	"golang.org/x/crypto/ssh"
)

// Checks the SSH connection to determine the type of device the client is
// connected to. Android devices run an ssh forwarder process that can be used
// to access ADB over SSH.
func NewClientInterface(ctx context.Context, identifier string, ssh *ssh.Client) (ClientInterface, error) {
	// TODO: Maybe we can give the ssh forwarder a more unique name.
	if "SSH-2.0-Go" == string(ssh.ServerVersion()) {
		return NewAdbOverSSHClient(identifier, ssh)
	} else {
		return &SSHClient{Client: ssh}, nil
	}
}
