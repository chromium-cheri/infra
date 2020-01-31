package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/maruel/subcommands"

	"infra/cmd/labtool/utils"
)

var llsCmd = &subcommands.Command{
	UsageLine: "lls",
	ShortDesc: "List log of previous audits on this machine",
	LongDesc:  "Lists the timestamps of the previous audit runs on the machine",
	CommandRun: func() subcommands.CommandRun {
		c := &lls{}
		// Attempt to use home dir for logs, failing which use /tmp
		home := "/tmp/labtool"
		home, _ = os.UserHomeDir()
		logdir := filepath.Join(home, ".labtool")
		c.Flags.StringVar(&c.logDir, "l", logdir, "Log directory")
		c.Flags.IntVar(&c.limit, "c", 10, "Limit to latest")
		c.Flags.IntVar(&c.index, "i", -1, `Index of the log. When set the statistics
of that particular run are returned. Including
a list of failed assets their locations and
errors related to their failure.`)
		return c
	},
}

type lls struct {
	subcommands.CommandRunBase
	logDir string
	limit  int
	index  int
}

func (c *lls) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	logs, err := utils.ListLogs(c.logDir)
	if err != nil {
		fmt.Println(err.Error())
		c.GetFlags().Usage()
		return -1
	}
	sort.Sort(logs)
	if c.index >= 0 && c.index < len(logs) {
		utils.PrintLogStatsAndResult(logs[c.index], c.index)
	} else {
		utils.PrintLogStats(logs, c.limit)
	}
	return 0
}
