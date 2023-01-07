package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// RdbPublishServiceStartCmd represents rdb publish service start cmd.
type RdbPublishServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewRdbPublishServiceStartCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &RdbPublishServiceStartCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(RdbPublishStartCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
