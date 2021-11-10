// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package localproxy

import (
	"context"
	"fmt"
)

var ports = map[string]int{
}
var lastPort = 2500

func RegHost(ctx context.Context, hostname string) error {
	if _, ok := ports[hostname]; !ok {
		p := get(ctx, hostname, lastPort)
		if p.Port() == lastPort {
			lastPort++
		}
		ports[hostname] = p.Port()
	}
	return nil
}

func BuildAddr(hostname string) string {
	p, ok := ports[hostname]
	if !ok {
		p = 22
	}
	return fmt.Sprintf("127.0.0.1:%d", p)
}
