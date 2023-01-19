package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CtrServiceStopCmd represents ctr service stop command.
type CtrServiceStopCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewCtrServiceStopCmd(executor interfaces.ExecutorInterface) *CtrServiceStopCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(CtrServiceStopCmdType, executor)
	cmd := &CtrServiceStopCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
