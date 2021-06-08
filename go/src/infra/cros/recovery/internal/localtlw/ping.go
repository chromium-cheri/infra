// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package localtlw

import (
	"bytes"
	"log"
	"net"
	"os/exec"
	"strconv"

	"go.chromium.org/luci/common/errors"
)

// ping represent simple network verification by ping by hostname.
func ping(addr string, count int) error {
	if addr == "" {
		return errors.Reason("ping: addr is empty").Err()
	}
	cmd := exec.Command("ping",
		addr,
		"-c",
		strconv.Itoa(count), // How many times we will ping.
		"-i",
		"1", // Set interval 2 seconds between pings.
		"-w",
		"10", // Set interval 10 seconds wait for reply.
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return errors.Annotate(err, stderr.String()).Err()
	}
	return nil
}

// lookupHostAddress provides ability to looks up the IP address for provided hostname.
func lookupHostAddress(hostname string) (string, error) {
	if hostname == "" {
		return "", errors.Reason("lookup address: hostname is empty").Err()
	}
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", errors.Annotate(err, "lookup address").Err()
	}
	if len(addrs) == 0 {
		return "", errors.Reason("lookup address %q: no associated IP", hostname).Err()
	}
	log.Printf("lookup address %q: associated with %q\n", hostname, addrs[0])
	return addrs[0], nil
}
