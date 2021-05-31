// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlw

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

// ping represent simple network verification by ping by hostname.
func ping(addr string, times int) error {
	if addr == "" {
		return errors.Reason("addr is not provided").Err()
	}
	cmd := exec.Command("ping",
		addr,
		"-c",
		fmt.Sprintf("%d", times), // How many times we will ping
		"-i",
		"2", // Set interval 2 seconds between pings
		"-w",
		"10", // Set interval 10 seconds wait for replay
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		log.Printf(stderr.String())
		return errors.Annotate(err, "ping").Err()
	}
	log.Printf("Successfull ping: %s\n", addr)
	return nil
}

// lookupHostAddress provides ability to looks up the IP address for provided hostname.
func lookupHostAddress(hostname string) (string, error) {
	if hostname == "" {
		return "", errors.Reason("The hostname is not provided").Err()
	}
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", errors.Reason("No IP addresses found for %s", hostname).Err()
	}
	return addrs[0], nil
}
