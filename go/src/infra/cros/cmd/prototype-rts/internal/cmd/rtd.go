package cmd

import (
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"infra/cros/cmd/prototype-rts/internal/rtd"
)

// StartContainerAndInvoke starts an RTD container and invokes a test against it.
func StartContainerAndInvoke() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "start-rtd-and-invoke",
		ShortDesc: "Starts an RTD and requisite RTS services, then runs Invocations against it.",
		LongDesc:  "Starts an RTD and requisite RTS services, then runs Invocations against it.",
		CommandRun: func() subcommands.CommandRun {
			c := &startContainerAndInvokeCommand{}
			c.InitFlags()
			c.Flags.StringVar(&c.rtdCommand, "rtd-command", "", "The executable that will run the RTD, e.g. \"tast\"")
			return c
		},
	}
}

type startContainerAndInvokeCommand struct {
	RtsFlags

	// TODO: currently not read anywhere
	rtdCommand string
}

func (scaic *startContainerAndInvokeCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, scaic, env)

	// Test that the requisite services are running locally.
	dialContext, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()
	if _, err := grpc.DialContext(dialContext, fmt.Sprintf(":%d", scaic.progressSinkPort), grpc.WithInsecure(), grpc.WithBlock()); err != nil {
		logging.Errorf(ctx, "Failed to connect to ProgressSinkService on port %d: %v", scaic.progressSinkPort, err)
		return 1
	}
	if _, err := grpc.DialContext(dialContext, fmt.Sprintf(":%d", scaic.tlsCommonPort), grpc.WithInsecure(), grpc.WithBlock()); err != nil {
		logging.Errorf(ctx, "Failed to connect to TlsCommonService on port %d: %v", scaic.tlsCommonPort, err)
		return 1
	}
	logging.Infof(ctx, "Validated that gRPC servers are running for ProgressSinkService and TlsService")

	if err := rtd.StartRTDContainer(ctx); err != nil {
		logging.Errorf(ctx, "StartRTDContainer: %v", err)
		return 1
	}
	if err := rtd.Invoke(ctx, int32(scaic.progressSinkPort), int32(scaic.tlsCommonPort)); err != nil {
		logging.Errorf(ctx, "Invoke: %v", err)
		return 1
	}
	if err := rtd.StopRTDContainer(ctx); err != nil {
		logging.Errorf(ctx, "StopRTDContainer: %v", err)
	}
	return 0
}
