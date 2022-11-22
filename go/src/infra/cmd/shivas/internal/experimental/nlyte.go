// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"context"
	"fmt"
	"strconv"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// DumpNlyteCmd dumps updated entries from Nlyte to UFS.
var DumpNlyteCmd = &subcommands.Command{
	UsageLine: "nlyte ...",
	ShortDesc: "Dump nlyte updates",
	LongDesc: `Dump nlyte updates from the provided json file.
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

	if c.updatedEntryFile == "" {
		return errors.New("Failed to dump asset from Nlyte: empty json filename")
	}

	var assetAndHosts ufspb.AssetAndHosts
	if err := utils.ParseJSONFile(c.updatedEntryFile, &assetAndHosts); err != nil {
		return fmt.Errorf("Failed to dump asset from Nlyte: %s", err)
	}

	failedAssets := []string{}

	for _, assetAndHostInfo := range assetAndHosts.GetRecords() {
		asset, updateMasks, err := c.parseRecord(ctx, assetAndHostInfo)
		if err != nil {
			if assetAndHostInfo.GetAssetName() != "" {
				failedAssets = append(failedAssets, assetAndHostInfo.GetAssetName())
			}
			fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", assetAndHostInfo.String(), err)
			continue
		}
		if _, err := ic.GetAsset(ctx, &ufsAPI.GetAssetRequest{
			Name: ufsUtil.AddPrefix(ufsUtil.AssetCollection, asset.GetName()),
		}); err != nil {
			if status.Code(err) == codes.NotFound {
				req := &ufsAPI.CreateAssetRequest{
					Asset: asset,
				}
				req.Asset.Name = ufsUtil.AddPrefix(ufsUtil.AssetCollection, req.Asset.Name)

				res, err := c.addAssetToUFS(ctx, ic, req)
				if err != nil {
					failedAssets = append(failedAssets, asset.GetName())
					fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", asset.String(), err)
					continue
				}
				utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
				fmt.Println("Successfully added the asset: ", res.GetName())
			} else {
				failedAssets = append(failedAssets, asset.GetName())
				fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", asset.GetName(), err)
			}
			continue
		}

		if _, err := utils.PrintExistingAsset(ctx, ic, asset.GetName()); err != nil {
			failedAssets = append(failedAssets, asset.GetName())
			fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", asset.GetName(), err)
			continue
		}

		asset.Name = ufsUtil.AddPrefix(ufsUtil.AssetCollection, asset.GetName())
		res, err := ic.UpdateAsset(ctx, &ufsAPI.UpdateAssetRequest{
			Asset:      asset,
			UpdateMask: updateMasks,
		})
		if err != nil {
			failedAssets = append(failedAssets, asset.GetName())
			fmt.Printf("Failed to dump asset %s from Nlyte: %s\n", asset.String(), err)
			continue
		}
		res.Name = ufsUtil.RemovePrefix(res.GetName())
		fmt.Println("The asset after update:")
		utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
		fmt.Printf("Successfully updated the asset %s\n", res.GetName())
	}

	if len(failedAssets) == 0 {
		return nil
	}
	return fmt.Errorf("Failed to dump the following assets from Nlyte: %v", failedAssets)
}

// parseRecord parses the input record and returns an Asset with parsed info included.
func (c *dumpNlyte) parseRecord(ctx context.Context, record *ufspb.AssetAndHostInfo) (*ufspb.Asset, *fieldmaskpb.FieldMask, error) {
	if record.GetAssetName() == "" {
		return nil, nil, fmt.Errorf("Failed to parse record: Empty AssetName\n")
	}

	// create update field masks.
	// TODO: add more field masks as we increase the amount of tracked field in Nlyte.
	m := &field_mask.FieldMask{
		Paths: []string{
			"location.position",
			"location.rack",
			"location.rack_id",
			"location.lab_id",
			"location.full_location_name",
		},
	}

	asset := &ufspb.Asset{
		Name: record.GetAssetName(),
		Location: &ufspb.Location{
			Position: strconv.Itoa(int(record.GetCabinetUNumber())),
			// TODO: Rack implementation right now is just a place holder because we don't have row and col info in Nlyte yet.
			Rack:             fmt.Sprintf("rack-%s", strconv.Itoa(int(record.GetCabinetAssetId()))),
			RackId:           record.GetCabinetAssetId(),
			LabId:            record.GetLocationGroup().GetLocationGroupId(),
			FullLocationName: record.GetLocationGroup().GetFullLocationName(),
		},
		Info: &ufspb.AssetInfo{
			AssetTag: record.GetAssetName(),
		},
	}

	for _, customField := range record.GetAssetInfo().GetCustomFields() {
		if customField.GetFieldName() == "Asset Type" {
			if val, ok := ufspb.AssetType_value[customField.GetFieldStringValue()]; ok {
				asset.Type = ufspb.AssetType(val)
				m.Paths = append(m.Paths, "type")
				continue
			}
			return nil, nil, fmt.Errorf("Failed to parse record: Invalid asset type: %s\n", customField.GetFieldStringValue())
		} else if customField.GetFieldName() == "Zone" {
			if val, ok := ufspb.Zone_value[customField.GetFieldStringValue()]; ok {
				asset.Location.Zone = ufspb.Zone(val)
				asset.Realm = ufsUtil.ToUFSRealm(ufspb.Zone(val).String())
				m.Paths = append(m.Paths, []string{"location.zone", "realm"}...)
				continue
			}
			return nil, nil, fmt.Errorf("Failed to parse record: Invalid zone type: %s\n", customField.GetFieldStringValue())
		}
	}

	return asset, m, nil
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
