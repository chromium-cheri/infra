package subcommands

import (
	"context"
	"fmt"
	"infra/cros/cmd/suite_scheduler/buildbucket"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	lucibb "go.chromium.org/luci/buildbucket/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

type bbCommand struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (b *bbCommand) setFlags() {
	return
}
func (b *bbCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {

	managedPool := requestpb.Request_Params_Scheduling_ManagedPool_value["MANAGED_POOL_QUOTA"]
	req := requestpb.Request{
		Params: &requestpb.Request_Params{
			HardwareAttributes: &requestpb.Request_Params_HardwareAttributes{
				Model:               "soraka",
				RequireStableDevice: true,
			},
			SoftwareAttributes: &requestpb.Request_Params_SoftwareAttributes{
				BuildTarget: &chromiumos.BuildTarget{
					Name: "soraka",
				},
			},
			SoftwareDependencies: []*requestpb.Request_Params_SoftwareDependency{
				{
					Dep: &requestpb.Request_Params_SoftwareDependency_ChromeosBuild{
						ChromeosBuild: "soraka-release/R121-15699.10.0",
					},
				},
			},
			Scheduling: &requestpb.Request_Params_Scheduling{
				Pool:      &requestpb.Request_Params_Scheduling_ManagedPool_{ManagedPool: requestpb.Request_Params_Scheduling_ManagedPool(managedPool)},
				QsAccount: "legacypool-suites",
			},
			Retry: &requestpb.Request_Params_Retry{},
			Metadata: &requestpb.Request_Params_Metadata{
				TestMetadataUrl:        "gs://chromeos-image-archive/soraka-release/R121-15699.10.0",
				DebugSymbolsArchiveUrl: "gs://chromeos-image-archive/soraka-release/R121-15699.10.0",
				ContainerMetadataUrl:   "gs://chromeos-image-archive/soraka-release/R121-15699.10.0/metadata/containers.jsonpb",
			},
			Time: &requestpb.Request_Params_Time{
				MaximumDuration: &durationpb.Duration{Seconds: 90000},
			},
			Decorations: &requestpb.Request_Params_Decorations{
				Tags: []string{
					"build:soraka-release/R121-15699.10.0",
					"label-pool:MANAGED_POOL_QUOTA",
					"ctp-fwd-task-name:TouchpadTouchReplay",
					"suite:touch_replay_touchpad",
					"analytics_name:TouchpadTouchReplay",
					"label-board:soraka",
				},
			},
			RunViaCft: true,
		},
		TestPlan: &requestpb.Request_TestPlan{
			Suite: []*requestpb.Request_Suite{
				{
					Name: "touch_replay_touchpad",
				},
			},
		},
	}

	bbClient, err := buildbucket.InitScheduler(context.Background(), &b.authFlags, true, true)
	if err != nil {
		fmt.Println(err)
		return 1
	}

	build, err := bbClient.Schedule(&req)
	if err != nil {
		fmt.Println(err)
		return 1

	}
	if build == nil {
		fmt.Println("nil build")
		os.Exit(1)
	}
	if build.Status != lucibb.Status_SUCCESS {
		fmt.Println("scheduling failed", build.Status)
		return 1
	}

	return 0

}

func GetbbCommand(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "test",
		LongDesc:  "test long",
		CommandRun: func() subcommands.CommandRun {
			cmd := &bbCommand{}
			cmd.authFlags = authcli.Flags{}
			cmd.authFlags.Register(cmd.GetFlags(), authOpts)
			cmd.setFlags()
			return cmd
		},
	}
}
