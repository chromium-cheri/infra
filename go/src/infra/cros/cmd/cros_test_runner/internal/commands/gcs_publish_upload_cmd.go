package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"

	"go.chromium.org/luci/common/errors"
)

// GcsPublishUploadCmd represents gcs publish upload cmd.
type GcsPublishUploadCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	GcsUrl string
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *GcsPublishUploadCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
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

func (cmd *GcsPublishUploadCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.GcsUrl == "" {
		return fmt.Errorf("Cmd %q missing dependency: %q", cmd.GetCommandType(), "GcsUrl")
	}

	cmd.GcsUrl = sk.GcsUrl
	return nil
}

func NewGcsPublishUploadCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &GcsPublishUploadCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(GcsPublishUploadCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
