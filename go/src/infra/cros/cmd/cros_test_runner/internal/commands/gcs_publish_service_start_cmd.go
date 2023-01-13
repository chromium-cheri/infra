package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"

	"go.chromium.org/luci/common/errors"
)

// GcsPublishServiceStartCmd represents gcs publish service cmd.
type GcsPublishServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	GcsPublishSrcDir string
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *GcsPublishServiceStartCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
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

func (cmd *GcsPublishServiceStartCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.GcsPublishSrcDir == "" {
		return fmt.Errorf("Cmd %q missing dependency: %q", cmd.GetCommandType(), "GcsPublishSrcDir")
	}

	cmd.GcsPublishSrcDir = sk.GcsPublishSrcDir

	return nil
}

func NewGcsPublishServiceStartCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &GcsPublishServiceStartCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(GcsPublishStartCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
