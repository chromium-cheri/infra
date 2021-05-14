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
func Ping(hostname string) (bool, error) {
	ip, err := lookupHost(hostname)
	if err != nil {
		return false, errors.Annotate(err, "ping").Err()
	}
	return ping(ip, 3)
}

func ping(ip string, times int) (bool, error) {
	cmd := exec.Command("ping", ip,
		fmt.Sprintf("-c %d", times), //How many times we will ping
		"-i 2",                      // set interval 2 seconds between pings
		"-w 10",                     // how long wait for replay
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return false, errors.Annotate(err, "ping").Err()
	}
	fmt.Printf("Successfull ping: %q\n", ip)
	return true, nil
}

// lookupHost is a helper function that looks up the IP address of the provided
// host by using the local resolver.
func lookupHost(hostname string) (string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("No IP addresses found for %s", hostname)
	}
	return addrs[0], nil
}
