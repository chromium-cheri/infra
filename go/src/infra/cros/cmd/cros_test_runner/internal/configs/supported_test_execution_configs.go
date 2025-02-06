// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configs

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
	tpcommon "go.chromium.org/chromiumos/infra/proto/go/test_platform/common"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/commoncommands"
	"infra/cros/cmd/common_lib/commonconfigs"
	"infra/cros/cmd/common_lib/commonexecutors"
	"infra/cros/cmd/cros_test_runner/data"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	"infra/cros/cmd/cros_test_runner/internal/executors"
)

// All currently supported command-executor pairs.

var InputValidationNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.BuildInputValidationCmdType, ExecutorType: executors.NoExecutorType}
var ParseEnvInfoNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ParseEnvInfoCmdType, ExecutorType: executors.NoExecutorType}
var InvServiceStartInvExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.InvServiceStartCmdType, ExecutorType: executors.InvServiceExecutorType}
var InvServiceStopInvExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.InvServiceStopCmdType, ExecutorType: executors.InvServiceExecutorType}
var LoadDutTopologyInvExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.LoadDutTopologyCmdType, ExecutorType: executors.InvServiceExecutorType}
var BuildDutTopologyInvExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.BuildDutTopologyCmdType, ExecutorType: executors.InvServiceExecutorType}
var CtrStartAsyncCtrExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.CtrServiceStartAsyncCmdType, ExecutorType: commonexecutors.CtrExecutorType}
var CtrStopCtrExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.CtrServiceStopCmdType, ExecutorType: commonexecutors.CtrExecutorType}
var GcloudAuthCtrExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.GcloudAuthCmdType, ExecutorType: commonexecutors.CtrExecutorType}
var DutServerStartCrosDutExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.DutServiceStartCmdType, ExecutorType: executors.CrosDutExecutorType}
var AndroidCompanionDutServerStartAndroidDutExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.AndroidCompanionDutServiceStartCmdType, ExecutorType: executors.AndroidDutExecutorType}
var AndroidProvisionServerStartAndroidProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.AndroidProvisionServiceStartCmdType, ExecutorType: executors.AndroidProvisionExecutorType}
var AndroidProvisionInstallAndroidProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.AndroidProvisionInstallCmdType, ExecutorType: executors.AndroidProvisionExecutorType}
var ProvisionServerStartCrosProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ProvisionServiceStartCmdType, ExecutorType: executors.CrosProvisionExecutorType}
var ProvisionInstallCrosProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ProvisonInstallCmdType, ExecutorType: executors.CrosProvisionExecutorType}
var TestServerStartCrosTestExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TestServiceStartCmdType, ExecutorType: executors.CrosTestExecutorType}
var TestsExecutionCrosTestExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TestsExecutionCmdType, ExecutorType: executors.CrosTestExecutorType}
var TestFinderServerStartCrosTestFinderExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TestFinderServiceStartCmdType, ExecutorType: executors.CrosTestFinderExecutorType}
var TestFinderExecutionCrosTestFinderExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TestFinderExecutionCmdType, ExecutorType: executors.CrosTestFinderExecutorType}
var GcsPublishStartCrosGcsPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GcsPublishStartCmdType, ExecutorType: executors.CrosGcsPublishExecutorType}
var GcsPublishUploadCrosGcsPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GcsPublishUploadCmdType, ExecutorType: executors.CrosGcsPublishExecutorType}
var RdbPublishStartCrosRdbPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.RdbPublishStartCmdType, ExecutorType: executors.CrosRdbPublishExecutorType}
var RdbPublishUploadCrosRdbPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.RdbPublishUploadCmdType, ExecutorType: executors.CrosRdbPublishExecutorType}
var TkoPublishStartCrosTkoPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TkoPublishStartCmdType, ExecutorType: executors.CrosTkoPublishExecutorType}
var TkoPublishUploadCrosTkoPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TkoPublishUploadCmdType, ExecutorType: executors.CrosTkoPublishExecutorType}
var CpconPublishStartCrosCpconPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.CpconPublishStartCmdType, ExecutorType: executors.CrosPublishExecutorType}
var CpconPublishUploadCrosCpconPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.CpconPublishUploadCmdType, ExecutorType: executors.CrosPublishExecutorType}
var ProcessResultsNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ProcessResultsCmdType, ExecutorType: executors.NoExecutorType}
var UpdateDutStateNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.UpdateDutStateCmdType, ExecutorType: executors.NoExecutorType}
var TkoDirectUploadNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.TkoDirectUploadCmdType, ExecutorType: executors.NoExecutorType}
var SSHStartTunnelSSHTunnelExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.SSHStartTunnelCmdType, ExecutorType: executors.SSHTunnelExecutorType}
var SSHStartReverseTunnelSSHTunnelExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.SSHStartReverseTunnelCmdType, ExecutorType: executors.SSHTunnelExecutorType}
var SSHStopTunnelsSSHTunnelExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.SSHStopTunnelsCmdType, ExecutorType: executors.SSHTunnelExecutorType}
var CacheServerStartCacheServerExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.CacheServerStartCmdType, ExecutorType: executors.CacheServerExecutorType}
var UpdateContainerImagesLocallyNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.UpdateContainerImagesLocallyCmdType, ExecutorType: executors.NoExecutorType}
var FetchContainerMetadataNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.FetchContainerMetadataCmdType, ExecutorType: executors.NoExecutorType}
var ParseArgsNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ParseArgsCmdType, ExecutorType: executors.NoExecutorType}
var DutVMCacheServerStartCacheServerExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.DutVMCacheServerStartCmdType, ExecutorType: executors.CacheServerExecutorType}
var DutVMGetImageCrosDutVMExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.DutVMGetImageCmdType, ExecutorType: executors.CrosDutVMExecutorType}
var DutServiceStartCrosDutVMExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.DutServiceStartCmdType, ExecutorType: executors.CrosDutVMExecutorType}
var VMProvisionServerStartCrosVMProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.VMProvisionServiceStartCmdType, ExecutorType: executors.CrosVMProvisionExecutorType}
var VMProvisionLeaseCrosVMProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.VMProvisionLeaseCmdType, ExecutorType: executors.CrosVMProvisionExecutorType}
var VMProvisionReleaseCrosVMProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.VMProvisionReleaseCmdType, ExecutorType: executors.CrosVMProvisionExecutorType}
var ContainerStartContainerExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.ContainerStartCmdType, ExecutorType: commonexecutors.ContainerExecutorType}
var ContainerCloseLogsContainerExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.ContainerCloseLogsCmdType, ExecutorType: commonexecutors.ContainerExecutorType}
var ContainerReadLogsContainerExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commoncommands.ContainerReadLogsCmdType, ExecutorType: commonexecutors.ContainerExecutorType}
var GenericProvisionGenericProvisionExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GenericProvisionCmdType, ExecutorType: executors.GenericProvisionExecutorType}
var GenericTestsGenericTestsExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GenericTestsCmdType, ExecutorType: executors.GenericTestsExecutorType}
var GenericPostProcessGenericPostProcessExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GenericPostProcessCmdType, ExecutorType: executors.GenericPostProcessExecutorType}
var GenericPublishGenericPublishExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GenericPublishCmdType, ExecutorType: executors.GenericPublishExecutorType}
var GenericServiceGenericServiceExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.GenericServiceCmdType, ExecutorType: executors.GenericServiceExecutorType}
var ParseDutTopologyNoExecutor = &commonconfigs.CommandExecutorPairedConfig{CommandType: commands.ParseDutTopologyCmdType, ExecutorType: commonexecutors.NoExecutorType}

// GenerateHwConfigs generates hw tests execution for lab environment.
func GenerateHwConfigs(ctx context.Context, cftHwStepsConfig *tpcommon.HwTestConfig, sk *data.HwTestStateKeeper, inputV2 *api.CrosTestRunnerDynamicRequest, isAndroidProvisionRequired bool) *commonconfigs.Configs {
	platform := common.GetBotProvider()
	if inputV2 != nil {
		return hwConfigsForPlatformV2(cftHwStepsConfig, inputV2, platform)
	}
	return hwConfigsForPlatform(cftHwStepsConfig, sk, platform, isAndroidProvisionRequired)
}

// hwConfigsForPlatform generates platform-specific configs.
// GCE platform will get configs for VM test on GCE.
// Non-GCE platforms (Drone and Unknown) will get configs for HW test on Drone.
func hwConfigsForPlatform(cftHwStepsConfig *tpcommon.HwTestConfig, sk *data.HwTestStateKeeper, platform common.SwarmingBotProvider, isAndroidProvisionRequired bool) *commonconfigs.Configs {
	// Overwrite configs that don't apply to VM test
	if platform == common.BotProviderGce {
		if cftHwStepsConfig == nil {
			cftHwStepsConfig = &tpcommon.HwTestConfig{}
		}
		// Skip DutTopology and Provision steps, as those are done in the
		// non-skippable Starting Dut Service step
		cftHwStepsConfig.SkipLoadingDutTopology = true
		cftHwStepsConfig.SkipProvision = true
		cftHwStepsConfig.SkipStartingDutService = false
	}
	mainConfigs := []*commonconfigs.CommandExecutorPairedConfig{}

	// Input validation and parse env commands
	mainConfigs = append(mainConfigs,
		InputValidationNoExecutor,
		ParseEnvInfoNoExecutor)

	// Dut topology commands
	if !cftHwStepsConfig.GetSkipLoadingDutTopology() {
		mainConfigs = append(mainConfigs,
			InvServiceStartInvExecutor,
			LoadDutTopologyInvExecutor,
			InvServiceStopInvExecutor,
			ParseDutTopologyNoExecutor)
	}

	// Start CTR and gcloud auth commands
	mainConfigs = append(mainConfigs,
		CtrStartAsyncCtrExecutor,
		GcloudAuthCtrExecutor)

	// Start dut server command
	if !cftHwStepsConfig.GetSkipStartingDutService() {
		if platform == common.BotProviderGce {
			// Prepare image, lease VM, start cache server before finally start Dut service
			mainConfigs = append(mainConfigs,
				DutVMGetImageCrosDutVMExecutor,
				VMProvisionServerStartCrosVMProvisionExecutor,
				VMProvisionLeaseCrosVMProvisionExecutor,
				ParseDutTopologyNoExecutor,
				DutVMCacheServerStartCacheServerExecutor,
				DutServiceStartCrosDutVMExecutor)
		} else {
			mainConfigs = append(mainConfigs,
				DutServerStartCrosDutExecutor)
			if isAndroidProvisionRequired {
				mainConfigs = append(mainConfigs,
					AndroidCompanionDutServerStartAndroidDutExecutor)
			}
		}
	}

	// Provision commands
	if !cftHwStepsConfig.GetSkipProvision() {
		if sk != nil {
			if _, ok := sk.ContainerImages[common.ServoNexus]; ok {
				mainConfigs = append(mainConfigs, ContainerStartContainerExecutor.WithRequired(true))
			}
		}
		mainConfigs = append(mainConfigs,
			ProvisionServerStartCrosProvisionExecutor,
			ProvisionInstallCrosProvisionExecutor)
		if isAndroidProvisionRequired {
			mainConfigs = append(mainConfigs,
				AndroidProvisionServerStartAndroidProvisionExecutor,
				AndroidProvisionInstallAndroidProvisionExecutor)
		}
	}

	// Test execution commands
	if !cftHwStepsConfig.GetSkipTestExecution() {
		mainConfigs = append(mainConfigs,
			TestServerStartCrosTestExecutor,
			TestsExecutionCrosTestExecutor,
			GcloudAuthCtrExecutor.WithRequired(true))
	}

	// Add support for dynamic command/executor for post-process.
	if !cftHwStepsConfig.GetSkipPostProcess() {
		mainConfigs = append(mainConfigs,
			ContainerStartContainerExecutor.WithRequired(true),
			GenericPostProcessGenericPostProcessExecutor.WithRequired(true))
	}

	// If VM run, release VM before publish
	if platform == common.BotProviderGce {
		mainConfigs = append(mainConfigs,
			VMProvisionReleaseCrosVMProvisionExecutor.WithRequired(true))
	}

	// Publish commands
	if !cftHwStepsConfig.GetSkipAllResultPublish() {
		// Re-auth as long test execution can expire previous auth
		mainConfigs = append(mainConfigs, GcloudAuthCtrExecutor)

		// Rdb publish commands
		if !cftHwStepsConfig.GetSkipRdbPublish() {
			mainConfigs = append(mainConfigs,
				RdbPublishStartCrosRdbPublishExecutor,
				RdbPublishUploadCrosRdbPublishExecutor)
		}

		// Gcs publish commands
		if !cftHwStepsConfig.GetSkipGcsPublish() {
			mainConfigs = append(mainConfigs,
				GcsPublishStartCrosGcsPublishExecutor.WithRequired(true),
				GcsPublishUploadCrosGcsPublishExecutor.WithRequired(true))
		}

		// Cpcon publish commands
		if cftHwStepsConfig.GetRunCpconPublish() {
			mainConfigs = append(mainConfigs,
				CpconPublishStartCrosCpconPublishExecutor.WithRequired(true),
				CpconPublishUploadCrosCpconPublishExecutor.WithRequired(true))
		}
	}

	// Stop CTR and result processing commands
	if platform == common.BotProviderGce {
		mainConfigs = append(mainConfigs,
			CtrStopCtrExecutor.WithRequired(true),
			ProcessResultsNoExecutor.WithRequired(true))
	} else {
		mainConfigs = append(mainConfigs,
			CtrStopCtrExecutor.WithRequired(true),
			UpdateDutStateNoExecutor.WithRequired(true),
			ProcessResultsNoExecutor.WithRequired(true))
	}

	return &commonconfigs.Configs{MainConfigs: mainConfigs, CleanupConfigs: []*commonconfigs.CommandExecutorPairedConfig{}}
}

func GeneratePreLocalConfigs(ctx context.Context) *commonconfigs.Configs {
	mainConfigs := []*commonconfigs.CommandExecutorPairedConfig{
		ParseArgsNoExecutor,
		FetchContainerMetadataNoExecutor,
		UpdateContainerImagesLocallyNoExecutor,
	}

	// Clean up configs. They will be executed if any failures occurs
	// in main configs. If any of the cleanup cmd is already executed,
	// they will be skipped.
	cleanupConfigs := []*commonconfigs.CommandExecutorPairedConfig{}

	return &commonconfigs.Configs{MainConfigs: mainConfigs, CleanupConfigs: cleanupConfigs}
}

// hwConfigsForPlatformV2 generates the command/executor pair configs for the CrosTestRunnerRequest.
func hwConfigsForPlatformV2(cftHwStepsConfig *tpcommon.HwTestConfig, inputV2 *api.CrosTestRunnerDynamicRequest, platform common.SwarmingBotProvider) *commonconfigs.Configs {
	mainConfigs := []*commonconfigs.CommandExecutorPairedConfig{}
	cleanupConfigs := []*commonconfigs.CommandExecutorPairedConfig{}

	// Overwrite configs that don't apply to VM test
	if platform == common.BotProviderGce {
		if cftHwStepsConfig == nil {
			cftHwStepsConfig = &tpcommon.HwTestConfig{}
		}
		// Skip DutTopology and Provision steps, as those are done in the
		// non-skippable Starting Dut Service step
		cftHwStepsConfig.SkipLoadingDutTopology = true
		cftHwStepsConfig.SkipProvision = true
		cftHwStepsConfig.SkipStartingDutService = false
	}

	mainConfigs = append(mainConfigs,
		InputValidationNoExecutor,
		ParseEnvInfoNoExecutor)

	if !cftHwStepsConfig.GetSkipLoadingDutTopology() {
		mainConfigs = append(mainConfigs,
			InvServiceStartInvExecutor,
			LoadDutTopologyInvExecutor,
			InvServiceStopInvExecutor,
			ParseDutTopologyNoExecutor)
	}

	// Start CTR and gcloud auth commands
	mainConfigs = append(mainConfigs,
		CtrStartAsyncCtrExecutor,
		GcloudAuthCtrExecutor,
		ContainerReadLogsContainerExecutor)

	if !cftHwStepsConfig.GetSkipStartingDutService() && platform == common.BotProviderGce {
		mainConfigs = append(mainConfigs,
			DutVMGetImageCrosDutVMExecutor,
			VMProvisionServerStartCrosVMProvisionExecutor,
			VMProvisionLeaseCrosVMProvisionExecutor,
			ParseDutTopologyNoExecutor)
	}

	// Add task configs
	mainConfigs = append(mainConfigs, generateTaskConfigs(inputV2, platform).MainConfigs...)

	// Stop CTR and result processing commands
	mainConfigs = append(mainConfigs,
		ContainerCloseLogsContainerExecutor.WithRequired(true),
		CtrStopCtrExecutor.WithRequired(true),
	)

	if platform != common.BotProviderGce {
		mainConfigs = append(mainConfigs, UpdateDutStateNoExecutor.WithRequired(true))
	}

	mainConfigs = append(mainConfigs, ProcessResultsNoExecutor.WithRequired(true))
	return &commonconfigs.Configs{MainConfigs: mainConfigs, CleanupConfigs: cleanupConfigs}
}

func GenerateLocalConfigs(ctx context.Context, sk *data.LocalTestStateKeeper) *commonconfigs.Configs {
	mainConfigs := []*commonconfigs.CommandExecutorPairedConfig{
		CtrStartAsyncCtrExecutor,
		GcloudAuthCtrExecutor,
	}

	if !sk.Args.SkipCacheServer {
		mainConfigs = append(mainConfigs,
			CacheServerStartCacheServerExecutor)
	}

	if !sk.Args.SkipSSHTunnel {
		mainConfigs = append(mainConfigs,
			SSHStartTunnelSSHTunnelExecutor)
	}

	if !sk.Args.SkipSSHReverseTunnel {
		mainConfigs = append(mainConfigs,
			SSHStartReverseTunnelSSHTunnelExecutor)
	}

	if !sk.Args.SkipBuildDutTopology {
		mainConfigs = append(mainConfigs,
			BuildDutTopologyInvExecutor)
	}

	mainConfigs = append(mainConfigs,
		ParseDutTopologyNoExecutor)

	if !sk.Args.SkipDutServer {
		mainConfigs = append(mainConfigs,
			DutServerStartCrosDutExecutor)
	}
	if !sk.Args.SkipProvision {
		mainConfigs = append(mainConfigs,
			ProvisionServerStartCrosProvisionExecutor,
			ProvisionInstallCrosProvisionExecutor)
	}
	if !sk.Args.SkipTestFinder {
		mainConfigs = append(mainConfigs,
			TestFinderServerStartCrosTestFinderExecutor,
			TestFinderExecutionCrosTestFinderExecutor)
	}
	if !sk.Args.SkipTest {
		mainConfigs = append(mainConfigs,
			TestServerStartCrosTestExecutor,
			TestsExecutionCrosTestExecutor)
	}

	// Cpcon publish commands
	if sk.Args.RunCpconPublish {
		mainConfigs = append(mainConfigs,
			CpconPublishStartCrosCpconPublishExecutor,
			CpconPublishUploadCrosCpconPublishExecutor)
	}

	mainConfigs = append(mainConfigs,
		CtrStopCtrExecutor,
		SSHStopTunnelsSSHTunnelExecutor,
		ProcessResultsNoExecutor)

	// Clean up configs. They will be executed if any failures occurs
	// in main configs. If any of the cleanup cmd is already executed,
	// they will be skipped.
	cleanupConfigs := []*commonconfigs.CommandExecutorPairedConfig{
		CtrStopCtrExecutor,
		SSHStopTunnelsSSHTunnelExecutor,
		ProcessResultsNoExecutor,
	}

	return &commonconfigs.Configs{MainConfigs: mainConfigs, CleanupConfigs: cleanupConfigs}
}

func generateTaskConfigs(inputV2 *api.CrosTestRunnerDynamicRequest, platform common.SwarmingBotProvider) *commonconfigs.Configs {
	mainConfigs := []*commonconfigs.CommandExecutorPairedConfig{}
	vmReleased := false

	for _, task := range inputV2.GetOrderedTasks() {
		for range task.GetOrderedContainerRequests() {
			mainConfigs = append(mainConfigs,
				ContainerStartContainerExecutor.WithRequired(task.Required))
		}
		switch task.Task.(type) {
		case *api.CrosTestRunnerDynamicRequest_Task_Provision:
			mainConfigs = append(mainConfigs,
				GenericProvisionGenericProvisionExecutor.WithRequired(task.Required))
		case *api.CrosTestRunnerDynamicRequest_Task_PreTest:
		case *api.CrosTestRunnerDynamicRequest_Task_Test:
			mainConfigs = append(mainConfigs,
				GenericTestsGenericTestsExecutor.WithRequired(task.Required),
				GcloudAuthCtrExecutor.WithRequired(task.Required))
		case *api.CrosTestRunnerDynamicRequest_Task_PostTest:
			mainConfigs = append(mainConfigs,
				GenericPostProcessGenericPostProcessExecutor.WithRequired(task.Required))
		case *api.CrosTestRunnerDynamicRequest_Task_Publish:
			if platform == common.BotProviderGce && !vmReleased {
				vmReleased = true
				mainConfigs = append(mainConfigs,
					VMProvisionReleaseCrosVMProvisionExecutor.WithRequired(true))
			}
			mainConfigs = append(mainConfigs,
				GenericPublishGenericPublishExecutor.WithRequired(task.Required))
		case *api.CrosTestRunnerDynamicRequest_Task_Generic:
			mainConfigs = append(mainConfigs,
				GenericServiceGenericServiceExecutor.WithRequired(task.Required))
		default:
		}
	}

	return &commonconfigs.Configs{MainConfigs: mainConfigs}
}
