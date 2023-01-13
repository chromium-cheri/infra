package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CtrServiceStopCmd represents ctr service stop command.
type CtrServiceStopCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewCtrServiceStopCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &CtrServiceStopCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(CtrServiceStopCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
