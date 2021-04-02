// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backfilling

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/genproto/protobuf/field_mask"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"

	"go.chromium.org/luci/grpc/prpc"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// GetAssetsCmd query assets by given asset tags.
var BackfillMachineLSEDeploymentCmd = &subcommands.Command{
	UsageLine: "backfill-machine-lse-deployment",
	ShortDesc: "backfill machine lse deployment",
	LongDesc:  `ackfill machine lse deployment`,
	CommandRun: func() subcommands.CommandRun {
		c := &backfillMachineLSEDeployment{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		c.outputFlags.Register(&c.Flags)
		return c
	},
}

type backfillMachineLSEDeployment struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
	outputFlags site.OutputFlags
}

func (c *backfillMachineLSEDeployment) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

var existingSerialToUUID = map[string]string{}

func (c *backfillMachineLSEDeployment) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace()
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	for serialNumber, uuid := range existingSerialToUUID {
		dr, err := ic.GetMachineLSEDeployment(ctx, &ufsAPI.GetMachineLSEDeploymentRequest{
			Name: ufsUtil.AddPrefix(ufsUtil.MachineLSEDeploymentCollection, serialNumber),
		})
		if err != nil {
			fmt.Println(err)
			continue
		}
		if dr.GetDeploymentIdentifier() != uuid {
			return fmt.Errorf("mismatched uuid for serial %s: current %s vs spanner %s", serialNumber, dr.GetDeploymentIdentifier(), uuid)
		}
	}
	return nil

	res, errs := utils.ConcurrentList(ctx, ic, ListHosts, []string{"os=macOS"}, 0, false, utils.FullMode(c.outputFlags.Full()))
	if len(errs) > 0 {
		fmt.Println("Fail to do some queries:")
		resErr := make([]error, 0, len(errs))
		for f, err := range errs {
			fmt.Printf("Filter %s: %s\n", f, err.Error())
			resErr = append(resErr, err)
		}
		return errors.MultiError(resErr)
	}

	machineNames := make([]string, len(res))
	machineToHostsMap := make(map[string]*ufspb.MachineLSE)
	for i, r := range res {
		lse := r.(*ufspb.MachineLSE)
		lse.Name = ufsUtil.RemovePrefix(lse.Name)
		machineNames[i] = lse.GetMachines()[0]
		machineToHostsMap[machineNames[i]] = lse
	}

	machines := utils.ConcurrentGet(ctx, ic, machineNames, GetSingleMachine)
	count := 0
	for _, m := range machines {
		mac := m.(*ufspb.Machine)
		macName := ufsUtil.RemovePrefix(mac.GetName())
		serialNumber := mac.GetSerialNumber()
		newHostname := machineToHostsMap[macName].GetName()

		fmt.Printf("=========================================\n")
		fmt.Printf("Processing %d/%d: serial %s, hostname %s\n", count+1, len(machines), serialNumber, newHostname)
		//count += 1
		dr, err := ic.GetMachineLSEDeployment(ctx, &ufsAPI.GetMachineLSEDeploymentRequest{
			Name: ufsUtil.AddPrefix(ufsUtil.MachineLSEDeploymentCollection, serialNumber),
		})
		if err != nil {
			fmt.Printf("Fail to get deployment record for %s: %s\n", serialNumber, err)
			if ufsUtil.IsNotFoundError(err) {
				fmt.Printf("Updating new deployment record for serial %s, hostname %s\n", serialNumber, newHostname)
				updatedDr, err := ic.UpdateMachineLSEDeployment(ctx, &ufsAPI.UpdateMachineLSEDeploymentRequest{
					MachineLseDeployment: &ufspb.MachineLSEDeployment{
						SerialNumber: serialNumber,
						Hostname:     newHostname,
					},
				})
				if err != nil {
					fmt.Printf("fail to update deployment record: %s\n", err)
				} else {
					fmt.Printf("after updating: %v\n", updatedDr)
				}
			}

		} else {
			dr.SerialNumber = ufsUtil.RemovePrefix(dr.SerialNumber)
			fmt.Printf("Before updating: %v\n", dr)
			var masks []string
			if dr.GetHostname() != newHostname {
				fmt.Printf("Updating hostname from %s to %s for serial %s\n", dr.GetHostname(), newHostname, serialNumber)
				dr.Hostname = newHostname
				masks = append(masks, "hostname")
			}
			if existingSerialToUUID[serialNumber] != "" && existingSerialToUUID[serialNumber] != dr.GetDeploymentIdentifier() {
				dr.DeploymentIdentifier = existingSerialToUUID[serialNumber]
				masks = append(masks, "deployment_identifier")
			}
			if len(masks) > 0 {
				updatedDr, err := ic.UpdateMachineLSEDeployment(ctx, &ufsAPI.UpdateMachineLSEDeploymentRequest{
					MachineLseDeployment: dr,
					UpdateMask: &field_mask.FieldMask{
						Paths: masks,
					},
				})
				if err != nil {
					fmt.Printf("fail to update deployment record: %s\n", err)
				} else {
					fmt.Printf("After updating: %v\n", updatedDr)
				}
				count += 1
			}
		}
		// if count >= 1 {
		// 	break
		// }
	}
	return nil
}

func (c *backfillMachineLSEDeployment) validateArgs() error {
	return nil
}

// ListHosts calls the list MachineLSE in UFS to get a list of MachineLSEs
func ListHosts(ctx context.Context, ic ufsAPI.FleetClient, pageSize int32, pageToken, filter string, keysOnly, full bool) ([]proto.Message, string, error) {
	req := &ufsAPI.ListMachineLSEsRequest{
		PageSize:  pageSize,
		PageToken: pageToken,
		Filter:    filter,
		KeysOnly:  keysOnly,
		Full:      full,
	}
	res, err := ic.ListMachineLSEs(ctx, req)
	if err != nil {
		return nil, "", err
	}
	protos := make([]proto.Message, len(res.GetMachineLSEs()))
	for i, lse := range res.GetMachineLSEs() {
		protos[i] = lse
	}
	return protos, res.GetNextPageToken(), nil
}

func GetSingleMachine(ctx context.Context, ic ufsAPI.FleetClient, name string) (proto.Message, error) {
	return ic.GetMachine(ctx, &ufsAPI.GetMachineRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineCollection, name),
	})
}
