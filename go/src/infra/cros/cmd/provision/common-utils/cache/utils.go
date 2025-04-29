// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cache enables interaction with the cache server.
package cache

import (
	"fmt"

	"github.com/pkg/errors"

	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// IPEndpointToHostPort formats an IpEndpoint proto message into a "host:port" string.
func IPEndpointToHostPort(i *lab_api.IpEndpoint) (string, error) {
	if len(i.GetAddress()) == 0 {
		return "", errors.New("IpEndpoint missing address")
	}
	if i.GetPort() == 0 {
		return "", errors.New("IpEndpoint missing port")
	}
	return fmt.Sprintf("%v:%v", i.GetAddress(), i.GetPort()), nil
}
