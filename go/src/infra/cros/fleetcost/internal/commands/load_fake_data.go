// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"net/http"
	"time"

	"github.com/maruel/subcommands"
	"google.golang.org/genproto/googleapis/type/money"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	prpc "go.chromium.org/luci/grpc/prpc"

	"infra/cmdsupport/cmdlib"
	models "infra/cros/fleetcost/api/models"
	fleetcostAPI "infra/cros/fleetcost/api/rpc"
	"infra/cros/fleetcost/internal/site"
)

// LoadFakeData loads fake data into a non-prod service.
var LoadFakeData *subcommands.Command = &subcommands.Command{
	UsageLine: "load-fake-data [options...]",
	ShortDesc: "load fake data to non-prod",
	LongDesc:  "load fake data to non-prod",
	CommandRun: func() subcommands.CommandRun {
		c := &loadFakeDataCommand{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.authFlags.RegisterIDTokenFlags(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type loadFakeDataCommand struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	commonFlags site.CommonFlags
}

// Run is the main entrypoint for loading fake data.
func (c *loadFakeDataCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *loadFakeDataCommand) innerRun(ctx context.Context, a subcommands.Application) error {
	host, err := c.commonFlags.Host()
	if err != nil {
		return errors.Annotate(err, "get cost result command").Err()
	}
	var httpClient *http.Client
	if !c.commonFlags.HTTP() {
		var err error
		httpClient, err = getSecureClient(ctx, host, c.authFlags)
		if err != nil {
			return errors.Annotate(err, "get cost result").Err()
		}
	}
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: host,
		Options: &prpc.Options{
			Insecure:      c.commonFlags.HTTP(),
			PerRPCTimeout: 30 * time.Second,
		},
	}
	fleetCostClient := fleetcostAPI.NewFleetCostPRPCClient(prpcClient)

	indicators := []*models.CostIndicator{
		{
			Board: "octopus-board",
			Model: "octopus-model",
			Sku:   "octopus-sku",
			Cost: &money.Money{
				CurrencyCode: "USD",
				Units:        12345,
			},
		},
	}

	var errs []error
	for _, indicator := range indicators {
		if _, err := fleetCostClient.CreateCostIndicator(ctx, &fleetcostAPI.CreateCostIndicatorRequest{
			CostIndicator: indicator,
		}); err != nil {
			errs = append(errs, err)
		}
	}

	if err := errors.Append(errs...); err != nil {
		return err
	}
	return nil
}
