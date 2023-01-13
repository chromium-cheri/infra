package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
	"io/ioutil"
	"os"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/lucictx"
	"go.chromium.org/luci/luciexe/build"
)

// ParseEnvInfoCmd represents parse env info cmd.
type ParseEnvInfoCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Updates
	HostName            string
	CurrentInvocationId string
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *ParseEnvInfoCmd) UpdateStateKeeper(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *ParseEnvInfoCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Parse environment information")
	defer func() { step.End(err) }()

	summary := []string{}

	botID := os.Getenv("SWARMING_BOT_ID")
	hostName := strings.TrimPrefix(botID, common.HwSwarmingBotIdPrefix)
	summary = append(summary, fmt.Sprintf("hostname: %s", hostName))
	cmd.HostName = hostName

	// Write all env vars to log for debugging
	envVarsLog := step.Log("environment vars")
	for _, e := range os.Environ() {
		envVarsLog.Write([]byte(fmt.Sprintf("%s\n", e)))
	}

	// write luci context (do not fail if any error occurs in this step)
	filePath := os.Getenv("LUCI_CONTEXT")
	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		logging.Infof(ctx, "Warning: reading luci context file at %s failed: %s", filePath, err)
	} else {
		writer := step.Log("luci_context")
		_, err = writer.Write(fileContents)
		if err != nil {
			logging.Infof(ctx, "Warning: writing luci context file contents at %s failed: %s", filePath, err)
		}
	}

	// Get current invocation name
	rdb := lucictx.GetResultDB(ctx)
	cmd.CurrentInvocationId = rdb.GetCurrentInvocation().GetName()
	summary = append(summary, fmt.Sprintf("currentInvocationId: %s", cmd.CurrentInvocationId))

	step.SetSummaryMarkdown(strings.Join(summary, "\n"))

	return nil
}

func (cmd *ParseEnvInfoCmd) updateHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if cmd.HostName != "" {
		sk.HostName = cmd.HostName
	}

	if cmd.CurrentInvocationId != "" {
		sk.CurrentInvocationId = cmd.CurrentInvocationId
	}

	return nil
}

func NewParseEnvInfoCmd() interfaces.CommandInterface {
	return &ParseEnvInfoCmd{AbstractSingleCmdByNoExecutor: &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: interfaces.NewAbstractCmd(ParseEnvInfoCmdType)}}
}
