// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"context"
	"fmt"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
	"strconv"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
)

// DumpNlyteCmd dumps updated entries from Nlyte to UFS.
var DumpNlyteCmd = &subcommands.Command{
	UsageLine: "nlyte ...",
	ShortDesc: "Dump nlyte updates",
	LongDesc: `Dump nlyte updates.
Example:
shivas nlyte -f testing.json`,
	CommandRun: func() subcommands.CommandRun {
		c := &dumpNlyte{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.updatedEntryFile, "f", "", "Path to a file containing AssetAndHosts specification in JSON format.")

		c.outputFlags.Register(&c.Flags)
		return c
	},
}

type dumpNlyte struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	updatedEntryFile string

	outputFlags site.OutputFlags
}

func (c *dumpNlyte) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *dumpNlyte) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, ufsUtil.OSNamespace)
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

	var assetAndHosts ufspb.AssetAndHosts
	if c.updatedEntryFile != "" {
		if err := utils.ParseJSONFile(c.updatedEntryFile, &assetAndHosts); err != nil {
			return err
		}
		for _, assetAndHostInfo := range assetAndHosts.GetRecords() {
			asset, err := c.parseRecord(ctx, assetAndHostInfo)
			if err != nil {
				fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", assetAndHostInfo.GetAssetName(), err)
				continue
			}
			if _, err := c.getSingle(ctx, ic, asset.Name); err != nil {
				if strings.Contains(err.Error(), "Entity not found") {
					req := &ufsAPI.CreateAssetRequest{
						Asset: asset,
					}
					req.Asset.Name = ufsUtil.AddPrefix(ufsUtil.AssetCollection, req.Asset.Name)

					res, err := c.addAssetToUFS(ctx, ic, req)
					if err != nil {
						fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", req.Asset.GetName(), err)
						continue
					}
					utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
					fmt.Println("Successfully added the asset: ", res.GetName())
				} else {
					fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", assetAndHostInfo.GetAssetName(), err)
				}
				continue
			}

			_, err = utils.PrintExistingAsset(ctx, ic, asset.Name)
			if err != nil {
				return err
			}
			asset.Name = ufsUtil.AddPrefix(ufsUtil.AssetCollection, asset.Name)
			res, err := ic.UpdateAsset(ctx, &ufsAPI.UpdateAssetRequest{
				Asset: asset,
			})
			if err != nil {
				return err
			}
			res.Name = ufsUtil.RemovePrefix(res.Name)
			fmt.Println("The asset after update:")
			utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
			fmt.Printf("Successfully updated the asset %s\n", res.Name)
		}
	} else {
		return errors.New("Failed to dump asset from Nlyte: empty json filename")
	}

	return nil
}

// parseRecord parses the input record and returns an Asset with parsed info included.
func (c *dumpNlyte) parseRecord(ctx context.Context, record *ufspb.AssetAndHostInfo) (*ufspb.Asset, error) {
	asset := &ufspb.Asset{
		Name: record.GetAssetName(),
		Tags: []string{strconv.Itoa(int(record.GetAssetId()))},
		Location: &ufspb.Location{
			Position: strconv.Itoa(int(record.GetCabinetUNumber())),
			// TODO: Rack implementation right now is just a place holder because we don't have row and col info in Nlyte yet.
			Rack:             fmt.Sprintf("rack-%s", strconv.Itoa(int(record.GetCabinetAssetId()))),
			RackId:           record.GetCabinetAssetId(),
			LabId:            record.GetLocationGroup().GetLocationGroupId(),
			FullLocationName: record.GetLocationGroup().GetFullLocationName(),
		},
	}

	for _, customField := range record.GetAssetInfo().GetCustomFields() {
		if customField.GetFieldName() == "Asset Type" {
			if val, ok := ufspb.AssetType_value[customField.GetFieldValue()]; ok {
				asset.Type = ufspb.AssetType(val)
				continue
			}
			return nil, fmt.Errorf("Failed to parse record: Invalid asset type: %s\n", customField.GetFieldValue())
		} else if customField.GetFieldName() == "Zone" {
			if val, ok := ufspb.Zone_value[customField.GetFieldValue()]; ok {
				asset.Location.Zone = ufspb.Zone(val)
				asset.Realm = ufsUtil.ToUFSRealm(ufspb.Zone(val).String())
				continue
			}
			return nil, fmt.Errorf("Failed to parse record: Invalid zone type: %s\n", customField.GetFieldValue())
		}
	}

	return asset, nil
}

// addAssetToUFS attempts to add given asset to UFS. Returns updated asset and error if any
func (c *dumpNlyte) addAssetToUFS(ctx context.Context, ic ufsAPI.FleetClient, req *ufsAPI.CreateAssetRequest) (*ufspb.Asset, error) {
	if req.Asset == nil {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Failed to add asset: Invalid input, Missing asset to add")
	}
	if req.Asset.Location == nil {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Failed to add asset %s: Invalid input, Missing any location information", req.Asset.GetName())
	}
	if req.Asset.Location.Rack == "" {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Failed to add asset %s: Invalid input, Missing rack", req.Asset.GetName())
	}
	if req.Asset.Location.Zone == ufspb.Zone_ZONE_UNSPECIFIED {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Failed to add asset %s: Invalid zone", req.Asset.GetName())
	}
	ufsAsset, err := ic.CreateAsset(ctx, req)
	if ufsAsset != nil {
		// Remove the prefix from the asset returned by UFS
		ufsAsset.Name = ufsUtil.RemovePrefix(ufsAsset.Name)
	}
	return ufsAsset, err
}

func (c *dumpNlyte) getSingle(ctx context.Context, ic ufsAPI.FleetClient, name string) (proto.Message, error) {
	return ic.GetAsset(ctx, &ufsAPI.GetAssetRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.AssetCollection, name),
	})
}
