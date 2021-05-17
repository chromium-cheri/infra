// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlw

import (
	"bytes"
	"fmt"
	"net"
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

// Ping represent simple network verification by ping by hostname.
func Ping(hostname string) error {
	return ping(hostname, 3)
}

func ping(addr string, times int) error {
	cmd := exec.Command("ping",
		addr,
		fmt.Sprintf("-c %d", times), //How many times we will ping
		"-i",
		"2", // set interval 2 seconds between pings
		"-w",
		"10", // how long wait for replay
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fmt.Print(stderr.String())
		return errors.Annotate(err, "ping").Err()
	}
	fmt.Printf("Successfull ping: %s\n", addr)
	return nil
}

// LookupHostAddress provides ability to looks up the IP address for provided hostname.
func LookupHostAddress(hostname string) (string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("No IP addresses found for %s", hostname)
	}
	return addrs[0], nil
}
