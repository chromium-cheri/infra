// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/devicemanagerclient"
	"infra/fleetconsole/internal/site"
)

var ListDevicesCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "list-devices [options...]",
	ShortDesc: "List the devices from device manager",
	LongDesc:  "List the devices from device manager.",
	CommandRun: func() subcommands.CommandRun {
		c := &listDevicesCommand{}
		c.Init()
		c.Flags.StringVar(&c.mode, "mode", "default", `how to ping DM {"default", "direct"}`)
		return c
	},
}

type listDevicesCommand struct {
	site.Subcommand
	// Possible modes are:
	// 1) "default"   <- default, through console server.
	// 2) "direct"    <- ping DM without an intermediary.
	mode string
}

// Run is the main entrypoint to the ping.
func (c *listDevicesCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *listDevicesCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Annotate(err, "list devices").Err()
	}
	switch c.mode {
	case "default":
		tally := 0

		client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP())
		if err != nil {
			return errors.Annotate(err, "list devices (default)").Err()
		}

		pageToken := ""
		for {
			resp, err := client.ListDevices(ctx, &fleetconsolerpc.ListDevicesRequest{
				PageSize:  1000,
				PageToken: pageToken,
			})
			if err != nil {
				return errors.Annotate(err, "list devices (default)").Err()
			}
			pageToken = resp.GetNextPageToken()
			showProto(a.GetOut(), resp)
			tally += len(resp.GetDevices())
			if pageToken == "" {
				break
			}
		}

		fmt.Fprintf(a.GetOut(), "processed %d records\n", tally)
		return nil
	case "direct":
		tally := 0
		client, err := dmClient(ctx, devicemanagerclient.DMProdURL, c.AuthFlags)
		if err != nil {
			return errors.Annotate(err, "list devies (direct)").Err()
		}

		iter := devicemanagerclient.ListDevicesIter(ctx, client, &api.ListDevicesRequest{
			PageSize: 1000,
		})

		for device, err := range iter {
			if err != nil {
				return err
			}
			showProto(a.GetOut(), device)
			tally++
		}

		fmt.Fprintf(a.GetOut(), "processed %d records\n", tally)
		return nil
	}
	return fmt.Errorf("bad mode %q", c.mode)
}
