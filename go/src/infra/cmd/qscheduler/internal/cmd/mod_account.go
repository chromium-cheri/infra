// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/cmd/qscheduler/internal/site"
)

// ModAccount subcommand: add an account.
var ModAccount = &subcommands.Command{
	UsageLine: "mod-account [-rate RATE...] [-charge-time CHARGE_TIME] [-fanout FANOUT] POOL_ID ACCOUNT_ID",
	ShortDesc: "Modify a quota account",
	LongDesc:  "Modify a quota account. Values that are unspecified will not be modified.",
	CommandRun: func() subcommands.CommandRun {
		c := &modAccountRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.Var(flag.StringSlice(&c.chargeRates), "rate", "Quota recharge rate for a given priority level. "+
			"May be specified multiple times, to specify charge rate at P0, P1, P2, etc. If specified, overwrites "+
			"the full charge-rate vector.")
		c.Flags.Var(flag.Int64Slice(&c.chargeTime), "charge-time",
			"Maximum amount of time (seconds) for which the account can accumulate quota.")
		c.Flags.Var(flag.Int64Slice(&c.fanout), "fanout", "Maximum number of concurrent tasks that account will pay for.")
		return c
	},
}

type modAccountRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	chargeRates []string
	chargeTime  []int64
	fanout      []int64
}

// validate validates command line arguments.
func (c *modAccountRun) validate(args []string) error {
	if len(args) < 2 {
		return errors.New("not enough arguments")
	}

	if len(args) > 2 {
		return errors.New("too many arguments")
	}

	if len(c.fanout) > 1 {
		return errors.New("specify fanout at most once")
	}

	if len(c.chargeTime) > 1 {
		return errors.New("specify charge-time at most once")
	}

	return nil
}

func (c *modAccountRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validate(args); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		c.Flags.Usage()
		return 1
	}

	poolID := args[0]
	accountID := args[1]

	chargeRateFloats, err := toFloats(c.chargeRates)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}

	ctx := cli.GetContext(a, c, env)

	adminClient, err := newAdminClient(ctx, &c.authFlags, &c.envFlags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create qsadmin client, due to error: %s\n", err.Error())
		return 1
	}

	req := &qscheduler.ModAccountRequest{
		AccountId: accountID,
		PoolId:    poolID,
	}

	if len(c.fanout) > 0 {
		req.MaxFanout = &wrappers.Int32Value{Value: int32(c.fanout[0])}
	}
	if len(c.chargeTime) > 0 {
		req.MaxChargeSeconds = &wrappers.FloatValue{Value: float32(c.chargeTime[0])}
	}
	if len(chargeRateFloats) > 0 {
		req.ChargeRate = chargeRateFloats
	}

	_, err = adminClient.ModAccount(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to modify account, due to error: %s\n", err.Error())
		return 1
	}

	fmt.Printf("Modified account %s in scheduler %s.\n", accountID, poolID)
	return 0
}
