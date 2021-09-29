// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging/gologger"
)

const progName = "mqlrunner"

func newApplication() *cli.Application {
	return &cli.Application{
		Name:  "mqlrunner",
		Title: "Experimental MQL runner",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			Run,
		},
	}
}

// SecretsDir returns an absolute path to a directory (in $HOME) to keep secret
// files in (e.g. OAuth refresh tokens) or an empty string if $HOME can't be
// determined (happens in some degenerate cases, it just disables auth token
// cache).
func SecretsDir() string {
	configDir := os.Getenv("XDG_CACHE_HOME")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".cache")
	}
	return filepath.Join(configDir, progName, "auth")
}

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults.
var DefaultAuthOptions = auth.Options{
	ClientID:     "446450136466-2hr92jrq8e6i4tnsa56b52vacp7t3936.apps.googleusercontent.com",
	ClientSecret: "uBfbay2KCy9t4QveJ-dOqHtp",
	SecretsDir:   SecretsDir(),
	Scopes:       []string{auth.OAuthScopeEmail, gitiles.OAuthScope},
}

var Run = &subcommands.Command{
	UsageLine: `run [query]`,
	ShortDesc: "run an MQL query",
	LongDesc:  "run an MQL query.",
	CommandRun: func() subcommands.CommandRun {
		r := &RunImpl{}
		r.authFlags.Register(&r.Flags, DefaultAuthOptions)
		return r
	},
}

type RunImpl struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (c *RunImpl) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *RunImpl) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return fmt.Errorf("expected exactly one positional argument")
	}
	query := args[0]
	ctx := cli.GetContext(a, c, env)
	authOptions, err := c.authFlags.Options()
	if err != nil {
		return errors.Annotate(err, "run: get auth options").Err()
	}
	atr := auth.NewAuthenticator(ctx, auth.InteractiveLogin, authOptions)
	hc, err := atr.Client()
	if err != nil {
		return errors.Annotate(err, "run: create client").Err()
	}
	reader := strings.NewReader(query)
	// Hardcode the dev instance!
	resp, err := hc.Post("https://monitoring.googleapis.com/v3/projects/drone-queen-dev/timeseries:Query", "application/json", reader)
	if err != nil {
		return errors.Annotate(err, "run: query time series").Err()
	}
	defer resp.Body.Close()
	// Read a smallish number of bytes at a time.
	buf := make([]byte, 10000)
	var rerr error
	for {
		_, rerr = resp.Body.Read(buf)
		if rerr != nil {
			break
		}
		fmt.Printf("%s", string(buf))
	}
	if rerr != io.EOF {
		return errors.Annotate(rerr, "run: error reading from response").Err()
	}
	return nil
}

func main() {
	mathrand.SeedRandomly()
	os.Exit(subcommands.Run(newApplication(), nil))
}
