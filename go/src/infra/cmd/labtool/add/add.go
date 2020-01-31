package add

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/asset"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/cros/lab_inventory/api/v1"
	"infra/cmd/labtool/site"
	"infra/cmdsupport/cmdlib"
)

var AddAssetCmd = &subcommands.Command{
	UsageLine: "add [options] -b <building> asset-tag",
	ShortDesc: "add the asset record to inventory",
	LongDesc:  "add asset record and its location to datastore",
	CommandRun: func() subcommands.CommandRun {
		c := &addAsset{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.Flags.StringVar(&c.lab, "lab", "", "Location of asset")
		c.Flags.StringVar(&c.state, "state", "DEPLOYED", "{DEPLOYED|UNDEPLOYED}")
		c.Flags.StringVar(&c.idtype, "type", "ASSET_TAG", "{ASSET_TAG|UUID}")
		c.Flags.StringVar(&c.aisle, "aisle", "", "Location of asset")
		c.Flags.StringVar(&c.row, "row", "", "Location of asset")
		c.Flags.StringVar(&c.rack, "rack", "", "Location of asset")
		c.Flags.StringVar(&c.shelf, "shelf", "", "Location of asset")
		c.Flags.StringVar(&c.position, "position", "", "Location of asset")
		return c
	},
}

type addAsset struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	lab       string
	aisle     string
	row       string
	rack      string
	shelf     string
	position  string
	state     string
	idtype    string
}

func (c *addAsset) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.exec(a, args, env); err != nil {
		//TODO: print error
		return 1
	}
	return 1
}

func (c *addAsset) exec(a subcommands.Application, args []string, env subcommands.Env) error {
	fmt.Println(args)
	if len(args) != 1 {
		return cmdlib.NewUsageError(c.Flags, "Must specify an asset tag")
	}
	assetTag := args[0]
	in := &asset.ChopsAsset{
		Id:    assetTag,
		State: asset.ChopsAsset_State(asset.ChopsAsset_State_value[c.state]),
		Location: &asset.Location{
			Lab:      c.lab,
			Aisle:    c.aisle,
			Row:      c.row,
			Rack:     c.rack,
			Shelf:    c.shelf,
			Position: c.position,
		},
	}
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    site.Prod.InventoryService,
		Options: site.DefaultPRPCOptions,
	})
	var tmp []*asset.ChopsAsset
	tmp = append(tmp, in)
	input := &fleet.AssetList{
		Asset: tmp,
	}
	ic.AddAsset(ctx, input)
	return nil
}
