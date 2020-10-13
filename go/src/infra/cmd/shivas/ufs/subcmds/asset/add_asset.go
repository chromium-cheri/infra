package asset

import (
	"fmt"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// AddAssetCmd add an asset to database
var AddAssetCmd = &subcommands.Command{
	UsageLine: "asset [options...]",
	ShortDesc: "Add an asset(Chromebook, servo, labstation)",
	LongDesc:  cmdhelp.AddAssetLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &addAsset{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.BoolVar(&c.interactive, "i", false, "Interactive mode")
		c.Flags.BoolVar(&c.scan, "scan", false, "scan location followed by asset using a barcode scanner")
		c.Flags.StringVar(&c.csv, "csv", "", "CSV file containing input")
		c.Flags.StringVar(&c.json, "json", "", "JSON file containing input")
		c.Flags.StringVar(&c.name, "name", "", "Asset tag of the asset")
		c.Flags.StringVar(&c.location, "location", "", "location of the asset in barcode format")
		c.Flags.StringVar(&c.lab, "lab", "", "Lab that the asset is in. One of "+strings.Join(ufsUtil.ValidZoneStr(), ", "))
		c.Flags.StringVar(&c.aisle, "aisle", "", "Aisle that the asset is in")
		c.Flags.StringVar(&c.row, "row", "", "Row that the asset is in")
		c.Flags.StringVar(&c.rack, "rack", "", "Rack that the asset is in")
		c.Flags.StringVar(&c.position, "position", "", "Position that the asset is in")
		c.Flags.StringVar(&c.assetType, "type", "", "Type of asset. Valid types: "+ufsUtil.ValidAssetTypeStr())
		return c
	},
}

type addAsset struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	interactive bool
	csv         string
	json        string
	scan        bool

	name      string
	location  string
	lab       string
	aisle     string
	row       string
	shelf     string
	rack      string
	position  string
	assetType string
	model     string
}

func (c *addAsset) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addAsset) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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

	var createAssetRequest ufsAPI.CreateAssetRequest

	if !c.interactive && c.json != "" && !c.scan && c.csv != "" {
		rawAsset, err := c.getAssetFromInputs()
		if err != nil {
			return err
		}
		createAssetRequest.Asset = rawAsset
	} else if c.json != "" {
		if err := utils.ParseJSONFile(c.json, &createAssetRequest); err != nil {
			return err
		}
	} else if c.csv != "" {
		fmt.Println("Not Implemented")
		return nil
	} else if c.interactive {
		fmt.Printf("Not implemented")
		return nil
	} else if c.scan {
		fmt.Printf("Not implemented")
		return nil
	}

	res, err := ic.CreateAsset(ctx, &createAssetRequest)
	if err != nil {
		return err
	}
	utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
	fmt.Println("Successfully added the asset: ", res.GetName())
	return nil
}
func (c *addAsset) validateArgs() error {
	if c.json == "" && c.csv == "" && !c.scan && !c.interactive {
		// Validate the raw inputs
		if c.name == "" || (c.location == "" && (c.lab == "" || c.rack == "")) {
			return cmdlib.NewQuietUsageError(c.Flags, "Insufficient information to create an asset. Need name, lab and rack to create asset")
		}
	}
	return nil
}

func (c *addAsset) getAssetFromInputs() (*ufspb.Asset, error) {
	if c.name == "" {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\nNeed '-name' to create an asset")
	}

	asset := &ufspb.Asset{
		Name:  c.name,
		Type:  getAssetType(c.assetType),
		Model: c.model,
	}

	var loc *ufspb.Location

	if loc, err := utils.GetLocation(c.location); err != nil {
		asset.Location = loc
	}

	if c.aisle != "" {
		loc.Aisle = c.aisle
	}
	if c.row != "" {
		loc.Row = c.row
	}
	if c.rack != "" {
		loc.Rack = c.rack
	}
	if c.shelf != "" {
		loc.Shelf = c.shelf
	}
	if c.position != "" {
		loc.Position = c.position
	}
	if c.lab != "" {
		loc.Zone = ufspb.Zone(ufspb.Zone_value[ufsUtil.StrToUFSZone[c.lab]])
	}
	asset.Location = loc
	return asset, nil
}

func getAssetType(assetType string) ufspb.AssetType {
	return ufspb.AssetType(ufspb.AssetType_value[strings.TrimSpace(assetType)])
}
