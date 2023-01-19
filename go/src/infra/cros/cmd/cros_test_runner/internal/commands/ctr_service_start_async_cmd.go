package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CtrServiceStartAsyncCmd represents ctr service start async command.
type CtrServiceStartAsyncCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewCtrServiceStartAsyncCmd(executor interfaces.ExecutorInterface) *CtrServiceStartAsyncCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(CtrServiceStartAsyncCmdType, executor)
	cmd := &CtrServiceStartAsyncCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
