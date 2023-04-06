// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipkg

import (
	"runtime"
	"strings"

	"infra/libs/cipkg/actions"
)

func NewPlatform(os, arch string) actions.Platform {
	p := actions.NewPlatform()
	p.Set("os", os)
	p.Set("arch", arch)
	return p
}

func CurrentPlatform() actions.Platform {
	return NewPlatform(runtime.GOOS, runtime.GOARCH)
}

func PlatformFromCIPD(cipdPlat string) actions.Platform {
	ss := strings.SplitN(cipdPlat, "-", 2)
	os, arch := ss[0], ss[1]
	if os == "mac" {
		os = "darwin"
	}
	if arch == "armv6l" {
		arch = "arm"
	}
	return NewPlatform(os, arch)
}
