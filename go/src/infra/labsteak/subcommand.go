package main

import (
	"context"
	"fmt"

	"infra/labsteak/v1"

	lscommon "infra/labsteak/common"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
)

// var dim = []string{
// 	"pool:ChromeOSSkylab",
// 	"label-model:brya",
// }

type labsteakV1App struct {
	subcommands.CommandRunBase
	authFlags         authcli.Flags
	labSteakPathInput string
}

var theLabSteak = make(map[string]lscommon.LabSteakDUT)

// getCmdUploadDebugSymbols builds the CLI command and captures flags.
func GetLabsteak(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "v1 <options>",
		ShortDesc: "using v1 api",
		CommandRun: func() subcommands.CommandRun {
			b := &labsteakV1App{}
			b.authFlags = authcli.Flags{}
			b.authFlags.Register(b.GetFlags(), authOpts)
			b.Flags.StringVar(&b.labSteakPathInput, "input", "", ("Path pointing towards a stored version of the LabSteak"))
			return b
		}}
}

// Run the Application.
func (b *labsteakV1App) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	fmt.Println("in main run")
	ctx := context.Background()
	
	// Needed because we set theLabSteak to results of it generation but it is
	// globally defined.
	var err error
	if b.labSteakPathInput == "" {
		theLabSteak, err = v1.GenerateNewLabsteak(ctx, &b.authFlags)
		if err != nil {
			fmt.Printf(err.Error())
			return 1
		}
	} else {
		theLabSteak, err := lscommon.IngestStoredLabsteak(b.labSteakPathInput)
		if err != nil {
			fmt.Printf(err.Error())
			return 1
		}

		err = lscommon.WriteToFile(theLabSteak, "./generated/ingested_test.json")
		if err != nil {
			fmt.Printf(err.Error())
			return 1
		}
	}

	return 0
}
