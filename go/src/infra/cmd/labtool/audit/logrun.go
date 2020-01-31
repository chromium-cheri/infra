package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/cros/lab_inventory/api/v1"
	"infra/cmd/labtool/site"
	"infra/cmd/labtool/utils"
	"infra/cmdsupport/cmdlib"
)

var lrunCmd = &subcommands.Command{
	UsageLine: "lrun",
	ShortDesc: "Run previous audit from logs",
	LongDesc:  "Runs the operations in the log of previous audits",
	CommandRun: func() subcommands.CommandRun {
		c := &lrun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		// Attempt to use home dir for logs, failing which use /tmp
		home := "/tmp/labtool"
		home, _ = os.UserHomeDir()
		logdir := filepath.Join(home, ".labtool")
		c.Flags.StringVar(&c.logDir, "l", logdir, "Log directory")
		c.Flags.IntVar(&c.idx, "i", 0, "Index of the log to run. Run lls for index")
		c.Flags.StringVar(&c.tStamp, "t", logdir, "Timestamp of log to run")
		return c
	},
}

type lrun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	logDir    string
	idx       int
	tStamp    string
}

func (c *lrun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	logs, err := utils.ListLogs(c.logDir)
	if err != nil {
		fmt.Println(err.Error())
		c.GetFlags().Usage()
		return -1
	}
	if c.idx >= len(logs) || c.idx < 0 {
		fmt.Println("Invalid index")
		c.GetFlags().Usage()
		return -1
	}
	sort.Sort(logs)
	runLog := logs[c.idx]
	ast, _ := utils.GetAssetsInOrder(runLog.Fpath)
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return 1
	}
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    site.Prod.InventoryService,
		Options: site.DefaultPRPCOptions,
	})
	u, err := utils.NewUpdater(ctx, ic, c.logDir)
	u.AddAsset(ast)
	u.Close()
	return 0
}
