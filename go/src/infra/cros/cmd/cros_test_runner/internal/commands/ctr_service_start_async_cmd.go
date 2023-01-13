package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CtrServiceStartAsyncCmd represents ctr service start async command.
type CtrServiceStartAsyncCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewCtrServiceStartAsyncCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &CtrServiceStartAsyncCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(CtrServiceStartAsyncCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
