package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// TestFinderServiceStartCmd represents test service start cmd.
type TestFinderServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewTestFinderServiceStartCmd(executor interfaces.ExecutorInterface) *TestFinderServiceStartCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(TestFinderServiceStartCmdType, executor)
	cmd := &TestFinderServiceStartCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
