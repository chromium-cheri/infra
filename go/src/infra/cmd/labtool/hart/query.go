// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hart

import (
	"fmt"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"
	"infra/cmd/labtool/site"
	"infra/cmdsupport/cmdlib"
	hart "infra/libs/cros/hart"
)

// QueryAssetCmd is a command
var QueryAssetCmd = &subcommands.Command{
	UsageLine: "query-asset [options] asset-tag",
	ShortDesc: "query hart by asset tag",
	LongDesc:  "query hart by asset tag",
	CommandRun: func() subcommands.CommandRun {
		c := &queryAsset{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.Flags.StringVar(&c.assetTag, "assetTag", "", "Asset tag of a ChromeOS device")
		return c
	},
}

type queryAsset struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	assetTag  string
}

func (c *queryAsset) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.exec(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *queryAsset) exec(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return cmdlib.NewUsageError(c.Flags, "Must specify an asset tag")
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	prpclient := &prpc.Client{
		C:       hc,
		Host:    "/bns/yb/borg/yb/bns/chromeos-hardware-request-tracker-api/prod.hardware-request-tracker-api/0",
		Options: site.DefaultPRPCOptions,
	}
	in := new(hart.GetHardwareRecordRequest)
	out := new(hart.GetHardwareRecordResponse)
	res := prpclient.Call(ctx, "chrome.crosbuilds.backend.hartapi.hardware.HardwareService", "GetHardwareRecords", in, out)
	fmt.Println(res)
	return nil
}
