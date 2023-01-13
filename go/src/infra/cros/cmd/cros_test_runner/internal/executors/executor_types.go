package executors

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// All supported executor types.
const (
	NoExecutorType             interfaces.ExecutorType = "NoExecutor"
	CrosProvisionExecutorType                          = "CrosProvisionExecutor"
	CrosTestExecutorType                               = "CrosTestExecutor"
	CrosDutExecutorType                                = "CrosDutExecutor"
	CtrExecutorType                                    = "CtrExecutor"
	InvServiceExecutorType                             = "InvServiceExecutor"
	CrosGcsPublishExecutorType                         = "CrosGcsPublishExecutor"
	CrosTkoPublishExecutorType                         = "CrosTkoPublishExecutor"
	CrosRdbPublishExecutorType                         = "CrosRdbPublishExecutor"
)
