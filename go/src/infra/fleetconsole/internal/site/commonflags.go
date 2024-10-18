// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package site

import (
	"errors"
	"flag"
	"fmt"

	"github.com/maruel/subcommands"
)

// CommonFlags are the flags common to all commands.
type CommonFlags struct {
	// local forces the use of the local protocol rather than https,
	// which makes sense because you're talking to a local service.
	local   bool
	dev     bool
	verbose bool
	address string
}

// Register the common flags.
func (fl *CommonFlags) Register(f *flag.FlagSet) {
	f.BoolVar(&fl.local, "local", false, "talk to the local project.")
	f.BoolVar(&fl.dev, "dev", false, "use the dev cloud run project")
	f.BoolVar(&fl.verbose, "verbose", false, "log verbosely")
	f.StringVar(&fl.address, "address", "", "a host:port address, \"\" by default")
}

// HTTP returns whether to use HTTP or HTTPS (default).
func (fl *CommonFlags) HTTP() bool {
	return fl.local
}

// Prod returns whether we are talking to prod or not.
func (fl *CommonFlags) Prod() bool {
	return !fl.local && !fl.dev
}

// Host returns the host to contact.
func (fl *CommonFlags) Host() (string, error) {
	switch {
	case fl.address != "":
		return fl.address, nil
	case fl.dev && !fl.local:
		return "", errors.New("dev service not yet implemented")
	case !fl.dev && fl.local:
		return "localhost:8800", nil
	case !fl.dev && !fl.local:
		return "", errors.New("prod service not yet implemented")
	default:
		return "", errors.New("-dev and -local are alternatives")
	}
}

// VerboseLog writes a log message to stderr precisely when the verbose setting is on.
func (fl *CommonFlags) VerboseLog(a subcommands.Application, message string) {
	if fl.verbose {
		fmt.Fprintf(a.GetErr(), "%s\n", message)
	}
}
