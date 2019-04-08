// Copyright (c) 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package system

import (
	"fmt"
	"io/ioutil"
	"os/exec"
	"strings"

	"golang.org/x/net/context"
	"howett.net/plist"
)

func osInformation() (string, string, string, error) {
	data, err := ioutil.ReadFile("/System/Library/CoreServices/SystemVersion.plist")
	cmd := exec.Command("sysctl", "kern.version")
	out, err_cmd := cmd.Output()

	if err_cmd != nil {
		out = strings.TrimSpace(strings.TrimPrefix(string(out), "kern.version:"))
	} else {
		out = ""
	}

	if err != nil {
		return "mac", "unknown", out, err
	}

	contents := map[string]interface{}{}
	if _, err := plist.Unmarshal(data, contents); err != nil {
		return "mac", "unknown", out, err
	}

	version, ok := contents["ProductVersion"]
	if !ok {
		return "mac", "unknown", out, fmt.Errorf("SystemVersion.plist is missing ProductVersion")
	}
	return "mac", version.(string), out, nil
}

func model(c context.Context) (string, error) {
	cmd := exec.CommandContext(c, "sysctl", "hw.model")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	s := string(out)
	return strings.TrimSpace(strings.TrimPrefix(s, "hw.model:")), nil
}
