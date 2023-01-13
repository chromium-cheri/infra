package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"

	"go.chromium.org/luci/common/errors"
)

// TkoPublishServiceStartCmd represents tko publish service cmd.
type TkoPublishServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	TkoPublishSrcDir string
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *TkoPublishServiceStartCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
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

func (cmd *TkoPublishServiceStartCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.TkoPublishSrcDir == "" {
		return fmt.Errorf("Cmd %q missing dependency: %q", cmd.GetCommandType(), "TkoPublishSrcDir")
	}

	cmd.TkoPublishSrcDir = sk.TkoPublishSrcDir

	return nil
}

func NewTkoPublishServiceStartCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &TkoPublishServiceStartCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(TkoPublishStartCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
