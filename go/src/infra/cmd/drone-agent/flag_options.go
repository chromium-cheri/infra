// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package main

import (
	"flag"

	"go.chromium.org/luci/common/errors"
)

var opts flagOptions

// flagOptions provides a set of allowed options to be passed as command-line flag.
type flagOptions struct {
	// versionFilePath is the path to a drone-agent version file.
	// This file should only contain the version i.e. 12345.
	versionFilePath string
	// trace denotes the backend used for OTel traces.
	// Options are: "gcp", "console", and "none". Default value is "none".
	trace string
}

func init() {
	flag.Func("trace", "Exporter for OTel traces. Valid options are \"gcp\", \"console\","+
		" and \"none\". Default is \"none\".", func(s string) error {
		switch s {
		case "gcp", "console", "none":
			opts.trace = s
			return nil
		default:
			return errors.Reason("invalid value %s. Allowed values are: %s", s, "console, gcp, none").Err()
		}
	})
	var versionFilePath = flag.String("version-file", "", "Path for drone-agent version file."+
		" This is reported to drone queen for analytics.")
	opts.versionFilePath = *versionFilePath
}
