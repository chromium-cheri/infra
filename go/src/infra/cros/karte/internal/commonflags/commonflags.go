// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commonflags

import (
	"flag"
	"fmt"

	"go.chromium.org/luci/auth"

	"infra/cros/karte/client"
	"infra/cros/karte/internal/errors"
)

// Flags are the flags shared by most Karte commands.
type Flags struct {
	// Environment selection
	Prod bool
	Dev  bool
}

// Environment returns the karte service that we're supposed to interact with
// as a string.
func (f Flags) Environment() string {
	switch {
	case f.Dev:
		return "dev"
	case f.Prod:
		return "prod"
	}
	return ""
}

// RegisterFlags registers the common flags.
func RegisterFlags(c *Flags, f *flag.FlagSet) {
	if c == nil {
		panic("common flags cannot be nil")
	}
	if f == nil {
		panic("flagset cannot be nil")
	}
	f.BoolVar(&c.Prod, "prod", false, "use prod karte")
	f.BoolVar(&c.Dev, "dev", false, "use dev karte")
}

func Validate(c *Flags) error {
	if c == nil {
		return errors.Reason("validate common flags: comon flags cannot be nil").Err()
	}
	// In terms of selecting an environment, the only
	// prohibited choice is picking both dev and prod.
	//
	// Picking neither is equivalent to picking a local Karte instance.
	if c.Prod && c.Dev {
		return errors.Reason(`cannot choose both "dev" and "prod"`).Err()
	}
	return nil
}

func SelectKarteConfig(environment string, o auth.Options) *client.Config {
	switch environment {
	case "":
		return client.LocalConfig(o)
	case "dev":
		return client.DevConfig(o)
	case "prod":
		return client.ProdConfig(o)
	}
	panic(fmt.Sprintf("unrecognized environment %q", environment))
}
