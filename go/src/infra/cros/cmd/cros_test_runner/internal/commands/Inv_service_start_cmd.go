package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// InvServiceStartCmd represents inventory service start cmd.
type InvServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewInvServiceStartCmd(executor interfaces.ExecutorInterface) interfaces.CommandInterface {
	cmd := &InvServiceStartCmd{SingleCmdByExecutor: interfaces.NewSingleCmdByExecutor(InvServiceStartCmdType, executor)}
	cmd.ConcreteCmd = cmd
	return cmd
}
