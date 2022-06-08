// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"
	"time"

	"infra/tools/vpython_ng/pkg/application"
	"infra/tools/vpython_ng/pkg/python"
	"infra/tools/vpython_ng/pkg/wheels"

	"go.chromium.org/luci/common/errors"
)

// This is a reimplementation of vpython targeting drop-in replacement. We
// tried to keep most of the features same, with some exceptions:
// - Environment VPYTHON_CLEAR_PYTHONPATH is not supported.
// - Argument -vpython-interpreter is not supported.
// - Argument -vpython-tool is partially supported.
//   - Subcommand install: Argument -name is not supported.
//   - Subcommand verify: No longer has a default set of verified tags.
//   - Subcommand delete: Not supported.
// - Spec config python_version is not supported.
// - Spec config virtualenv is not supported.
func main() {
	app := application.Application{
		PruneThreshold:    7 * 24 * time.Hour, // One week.
		MaxPrunesPerSweep: 3,

		Environments: os.Environ(),
		Arguments:    os.Args[1:],
	}
	app.Initialize()

	app.Must(app.ParseEnvs())
	app.Must(app.ParseArgs())

	if app.Bypass {
		// no-op for tool mode if we are bypassing vpython
		if app.ToolMode != "" {
			return
		}
		app.Must(app.ExecutePython())
		return
	}

	app.Must(app.LoadSpec())
	env := python.NewEnvironment(python.Versions{
		CPython:    "version:2@3.8.10.chromium.24",
		VirtualENV: "version:2@16.7.10.chromium.7",
	})
	wheel, err := wheels.FromSpec(app.VpythonSpec, env.Pep425Tags())
	if err != nil {
		app.Fatal(err)
	}
	venv := env.WithWheels(wheel)

	if app.ToolMode != "" {
		app.Must(func() error {
			switch app.ToolMode {
			case "install":
				app.PruneThreshold = 0
				return app.BuildVENV(venv)
			case "verify":
				return wheels.Verify(app.VpythonSpec)
			default:
				return errors.Reason("unknown -vpython-tool command: %s", app.ToolMode).Err()
			}
		}())
		return
	}

	app.Must(app.BuildVENV(venv))
	app.Must(app.ExecutePython())
}
