package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"

	artifactpb "go.chromium.org/chromiumos/config/go/test/artifact"
	"go.chromium.org/luci/common/errors"
)

// RdbPublishUploadCmd represents rdb publish upload cmd.
type RdbPublishUploadCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	CurrentInvocationId string
	TestResultForRdb    *artifactpb.TestResult
	StainlessUrl        string
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *RdbPublishUploadCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *RdbPublishUploadCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.CurrentInvocationId == "" {
		return fmt.Errorf("Cmd %q missing dependency: %q", cmd.GetCommandType(), "CurrentInvocationId")
	}
	if sk.StainlessUrl == "" {
		return fmt.Errorf("Cmd %q missing dependency: %q", cmd.GetCommandType(), "StainlessUrl")
	}
	testResult, err := cmd.constructTestResultFromStateKeeper(ctx, sk)
	if err != nil {
		return errors.Annotate(err, fmt.Sprintf("Cmd %q missing dependency: %q :", cmd.GetCommandType(), "TestResultForRdb")).Err()
	}

	cmd.CurrentInvocationId = sk.CurrentInvocationId
	cmd.StainlessUrl = sk.StainlessUrl
	cmd.TestResultForRdb = testResult

	return nil
}

func (cmd *RdbPublishUploadCmd) constructTestResultFromStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) (*artifactpb.TestResult, error) {
	// TODO (azrahman): construct test result here with mandatory information. Temporarily using mocked data for testing.
	return common.GetMockedTestResultProto(), nil
}

func NewRdbPublishUploadCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &RdbPublishUploadCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(RdbPublishUploadCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
