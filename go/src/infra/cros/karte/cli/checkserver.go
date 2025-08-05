// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cli

import (
	"fmt"
	"net/http"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/karte/internal/site"
)

// CheckServer checks the status of the Karte server.
var CheckServer = &subcommands.Command{
	UsageLine: `check-server`,
	ShortDesc: `health check for server`,
	LongDesc:  `Check the health of the Karte server.`,
	CommandRun: func() subcommands.CommandRun {
		r := &checkServerRun{}
		r.authFlags.Register(&r.Flags, site.DefaultAuthOptions)
		// TODO(gregorynisbet): add envFlags.
		return r
	},
}

// checkServerRun stores the arguments for the check-server command.
// Its lifetime is the lifetime of the check-server command.
type checkServerRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

// Run runs the check-server command and returns an exit status.
func (c *checkServerRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// innerRun runs the check-server command and returns a go-level error.
func (c *checkServerRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	// TODO(gregorynisbet): Replace hardcoded Karte server with arguments.
	resp, err := http.Get(fmt.Sprintf("http://%s/hello-world", site.DefaultCLIKarteServer))
	if err != nil {
		return errors.Fmt("get request: %w", err)
	}
	switch resp.StatusCode {
	case 200:
		fmt.Fprintf(a.GetOut(), "200\n")
		return nil
	}
	_, err = fmt.Fprintf(a.GetOut(), "%#v", resp)
	if err != nil {
		return errors.Fmt("printing HTTP response: %w", err)
	}
	return errors.Fmt("check-server: bad status code %d", resp.StatusCode)
}
