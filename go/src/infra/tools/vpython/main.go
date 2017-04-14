// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/hardcoded/chromeinfra"
	"github.com/luci/luci-go/vpython/api/vpython"
	"github.com/luci/luci-go/vpython/application"
	"github.com/luci/luci-go/vpython/cipd"

	cipdClient "github.com/luci/luci-go/cipd/client/cipd"
	cipdCommon "github.com/luci/luci-go/cipd/client/cipd/common"
)

var cipdPackageLoader = cipd.PackageLoader{
	Options: cipdClient.ClientOptions{
		ServiceURL: chromeinfra.CIPDServiceURL,
		UserAgent:  "vpython",
	},
	Template: getCIPDTemplatesForEnvironment,
}

var defaultConfig = application.Config{
	PackageLoader: &cipdPackageLoader,
	VENVPackage: vpython.Spec_Package{
		Name:    "infra/python/virtualenv",
		Version: "version:15.1.0",
	},
	PruneThreshold:    7 * 24 * time.Hour, // One week.
	MaxPrunesPerSweep: 3,
	MaxScriptPathLen:  127, // Maximum POSIX shebang length.

	Verification: verificationGen,
}

func main() {
	// Configure our CIPD client based on enviornment. This aligns with the
	// enviornment used by the normal CIPD CLI client.
	if v := os.Getenv(cipdCommon.CIPDCacheDir); v != "" {
		cipdPackageLoader.Options.CacheDir = v
	}
	if v := os.Getenv(cipdCommon.CIPDHTTPUserAgentPrefix); v != "" {
		cipdPackageLoader.Options.UserAgent = fmt.Sprintf("%s/%s", v, cipdClient.UserAgent)
	}

	os.Exit(defaultConfig.Main(context.Background()))
}

func pep425TagSelector(tags []*vpython.Environment_Pep425Tag) *vpython.Environment_Pep425Tag {
	var best *vpython.Environment_Pep425Tag
	isBetter := func(t *vpython.Environment_Pep425Tag) bool {
		switch {
		case best == nil:
			return true
		case t.Count() > best.Count():
			// More populated fields is more specificity.
			return true
		case best.AnyArch() && !t.AnyArch():
			// More specific architecture is preferred.
			return true
		case strings.HasPrefix(best.Arch, "linux_") && strings.HasPrefix(t.Arch, "manylinux1_"):
			// Linux: Prefer "manylinux_" to "linux_".
			return true
		case strings.HasPrefix(best.Version, "py") && !strings.HasPrefix(t.Version, "py"):
			// Prefer specific Python (e.g., cp27) version over generic (e.g., py27).
			return true

		default:
			return false
		}
	}

	for _, t := range tags {
		if isBetter(t) {
			best = t
		}
	}
	return best
}

func getCIPDTemplatesForEnvironment(c context.Context, e *vpython.Environment) (map[string]string, error) {
	return nil, nil
}
