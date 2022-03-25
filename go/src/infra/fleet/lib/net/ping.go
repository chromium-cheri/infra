// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ping

import (
	"bytes"
	"errors"
	"os/exec"
)

var (
	fpingAlive       = []byte(" is alive")
	fpingUnreachable = []byte(" is unreachable")
	fpingNotKnown    = []byte(" Name or service not known")
)

// Fping ...
func Fping(host string) (pingable bool, knownHost bool, err error) {
	out, err := exec.Command("/usr/bin/fping", host).CombinedOutput()
	switch {
	case bytes.Contains(out, fpingAlive):
		return true, true, nil
	case bytes.Contains(out, fpingUnreachable):
		return false, true, nil
	case bytes.Contains(out, fpingNotKnown):
		return false, false, errors.New(string(out))
	}
	return false, false, err
}
