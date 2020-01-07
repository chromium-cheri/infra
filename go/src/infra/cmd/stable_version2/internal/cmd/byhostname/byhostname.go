package byhostname

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmdsupport/cmdlib"
	"infra/sites/skylabenv"
)

// GetStableVersion gets the stable version for a particular dut by hostname
var GetStableVersion = &subcommands.Command{
	UsageLine: "get-stable-version HOSTNAME",
	ShortDesc: "get stable version information for DUT by hostname",
	LongDesc:  "get stable version information for DUT by hosname.",
	CommandRun: func() subcommands.CommandRun {
		c := &getStableVersionRun{}
		c.authFlags.Register(&c.Flags, skylabenv.DefaultAuthOptions)
		return c
	},
}

type getStableVersionRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  cmdlib.EnvFlags
}

func (c *getStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a.GetErr(), errors.Annotate(err, "get-stable-version").Err())
		return 1
	}
	return 0
}

func (c *getStableVersionRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return cmdlib.NewUsageError(c.Flags, "want 1 argument, have %d", len(args))
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: skylabenv.DefaultPRPCOptions,
	})

	sv, err := callStableVersion(ctx, ic, args[0])
	if err != nil {
		return err
	}

	bw := bufio.NewWriter(os.Stdout)
	defer bw.Flush()
	return printResponseJSON(bw, sv)
}

func callStableVersion(ctx context.Context, ic fleet.InventoryClient, hostname string) (*fleet.GetStableVersionResponse, error) {
	resp, err := ic.GetStableVersion(ctx, &fleet.GetStableVersionRequest{Hostname: hostname})
	if err != nil {
		msg := fmt.Sprintf("get stable version for (%s)", hostname)
		return nil, errors.Annotate(err, msg).Err()
	}
	return resp, nil
}

func printResponseJSON(w io.Writer, resp *fleet.GetStableVersionResponse) error {
	defer io.WriteString(w, "\n")
	m := jsonpb.Marshaler{
		EnumsAsInts: false,
		Indent:      "\t",
	}
	return m.Marshal(w, resp)
}
