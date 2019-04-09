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

func osInformation(c context.Context) (string, string, string, error) {
	data, err := ioutil.ReadFile("/System/Library/CoreServices/SystemVersion.plist")
	cmd := exec.CommandContext(c, "sysctl", "kern.version")
	out, err_cmd := cmd.Output()
	kernVersion := ""

	if err_cmd != nil {
		kernVersion = strings.TrimSpace(strings.TrimPrefix(string(out), "kern.version:"))
	}

	fmt.Println(kernVersion, err_cmd)
	if err != nil {
		return "mac", "unknown", kernVersion, err
	}

	contents := map[string]interface{}{}
	if _, err := plist.Unmarshal(data, contents); err != nil {
		return "mac", "unknown", kernVersion, err
	}

	version, ok := contents["ProductVersion"]
	if !ok {
		return "mac", "unknown", kernVersion, fmt.Errorf("SystemVersion.plist is missing ProductVersion")
	}
	return "mac", version.(string), kernVersion, nil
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
