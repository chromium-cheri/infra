// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

// This is the entrypoint for the Karte service in production and dev.
// Control is transferred here, inside the Docker container, when the
// application starts.

import (
	"flag"
	"fmt"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"

	"infra/cros/karte/app/config"
)

// entrypoint is the type of a function that takes a server instance
// and then registers all of its handlers &c.
type entrypoint func(src *server.Server) error

// makeEntrypoint is the server entrypoint. It installs services
// and sets up background processes.
func makeEntrypoint(cfgLoader *config.Loader) entrypoint {
	return func(src *server.Server) error {
		// TODO(gregorynisbet): use the config for something, don't just load it
		if err := cfgLoader.Reload(); err != nil {
			return err
		}
		return fmt.Errorf("not implemented")
	}
}

// Transfer control to the LUCI server
func main() {
	modules := []module.Module{
		gaeemulation.NewModuleFromFlags(),
	}

	fs := flag.CommandLine
	cfgPath := ""
	fs.StringVar(&cfgPath, "karte-config", "", "Path to Karte config file")

	cfgLoader := config.NewLoader(cfgPath)

	server.Main(nil, modules, makeEntrypoint(cfgLoader))
}
