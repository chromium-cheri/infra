// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package version

import (
	"fmt"
	"runtime/debug"
	"strings"

	"go.chromium.org/infra/build/siso/toolsupport/cipdutil"
)

// Info contains version info.
var Info = make(map[string]string)

func init() {
	cipdver, err := cipdutil.StartupVersion()
	if err != nil {
		Info["error"] = fmt.Sprintf("cannot determine CIPD package version: %s", err)
		return
	}
	if cipdver.PackageName != "" {
		Info["cipd_package_name"] = cipdver.PackageName
		Info["cipd_instance_id"] = cipdver.InstanceID
		return
	}
	buildInfo, ok := debug.ReadBuildInfo()
	if ok {
		if buildInfo.GoVersion != "" {
			Info["go_version"] = buildInfo.GoVersion
		}
		Info["go_module_path"] = buildInfo.Main.Path
		Info["go_module_version"] = buildInfo.Main.Version
		Info["go_module_sum"] = buildInfo.Main.Sum
		for _, s := range buildInfo.Settings {
			if strings.HasPrefix(s.Key, "vcs.") || strings.HasPrefix(s.Key, "-") {
				Info[fmt.Sprintf("build_%s", s.Key)] = s.Value
			}
		}
	} else {
		Info["error"] = "go build info not found"
	}
}
