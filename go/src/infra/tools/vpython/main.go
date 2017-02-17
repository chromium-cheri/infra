// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"os"
	"time"

	"github.com/luci/luci-go/hardcoded/chromeinfra"
	"github.com/luci/luci-go/vpython/api/env"
	"github.com/luci/luci-go/vpython/application"
	"github.com/luci/luci-go/vpython/cipd"

	cipdClient "github.com/luci/luci-go/cipd/client/cipd"

	"golang.org/x/net/context"
)

var defaultApplication = application.A{
	PackageLoader: &cipd.PackageLoader{
		Options: cipdClient.ClientOptions{
			ServiceURL: chromeinfra.CIPDServiceURL,
			UserAgent:  "vpython",
		},
	},
	VENVPackage: env.Spec_Package{
		Path:    "infra/python/virtualenv",
		Version: "version:15.1.0",
	},
	PruneThreshold: 7 * 24 * time.Hour, // One week.
	PruneLimit:     3,
}

func main() {
	rv := defaultApplication.Main(context.Background())
	os.Exit(rv)
}
