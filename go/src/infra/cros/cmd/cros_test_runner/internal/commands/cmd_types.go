package commands

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// All supported command types.
const (
	ProvisionServiceStartCmdType interfaces.CommandType = "ProvisionServiceStart"
	TestServiceStartCmdType      interfaces.CommandType = "TestServiceStart"
	TestServiceStopCmdType       interfaces.CommandType = "TestServiceStop"
	TestsExecutionCmdType        interfaces.CommandType = "TestsExecution"
	ProvisonInstallCmdType       interfaces.CommandType = "ProvisonInstall"
	ProvisionServiceStopCmdType  interfaces.CommandType = "ProvisionServiceStop"
	CtrServiceStartAsyncCmdType  interfaces.CommandType = "CtrServiceStartAsync"
	CtrServiceStopCmdType        interfaces.CommandType = "CtrServiceStop"
	GcloudAuthCmdType            interfaces.CommandType = "GcloudAuth"
	InvServiceStartCmdType       interfaces.CommandType = "InvServiceStart"
	InvServiceStopCmdType        interfaces.CommandType = "InvServiceStop"
	LoadDutTopologyCmdType       interfaces.CommandType = "LoadDutTopology"
	DutServiceStartCmdType       interfaces.CommandType = "DutServiceStart"
	DutServiceStopCmdType        interfaces.CommandType = "DutServiceStop"
	BuildInputValidationCmdType  interfaces.CommandType = "BuildInputValidation"
	ParseEnvInfoCmdType          interfaces.CommandType = "ParseEnvInfoCmdType"
	GcsPublishStartCmdType       interfaces.CommandType = "GcsPublishStart"
	TkoPublishStartCmdType       interfaces.CommandType = "TkoPublishStart"
	RdbPublishStartCmdType       interfaces.CommandType = "RdbPublishStart"
	GcsPublishUploadCmdType      interfaces.CommandType = "GcsPublishUpload"
	TkoPublishUploadCmdType      interfaces.CommandType = "TkoPublishUpload"
	RdbPublishUploadCmdType      interfaces.CommandType = "RdbPublishUpload"
)
