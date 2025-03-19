// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates"
	dynamic_builders "go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/builders"
	dynamic_common "go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/common"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/generators"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/commonbuilders"
)

var (
	DefaultBranch = "git_main-al-dev"
	PDKBranch     = "partner-brya-temp-main-al-dev-fs"
)

// GenerateDynamicProvisionUpdates generates and updates the provision components of the request
func GenerateDynamicProvisionUpdates(req *api.InternalTestplan, updater *ALProvisionRequestUpdater, log *log.Logger) error {
	modifyProvisionRequest(req, updater, log)
	if err := updateProvisionInstallPath(req, updater, log); err != nil {
		return err
	}
	return nil
}

func modifyProvisionRequest(req *api.InternalTestplan, updater *ALProvisionRequestUpdater, log *log.Logger) {
	log.Printf("Adding AL provisioning dynamic updates...")
	if updater.ProvisionPath == "" {
		return
	}

	servodId := dynamic_common.NewTaskIdentifier(common.ServoNexus).AddDeviceId(dynamic_common.NewPrimaryDeviceIdentifier())
	taskID := dynamic_common.NewTaskIdentifier(common.CrosProvision).AddDeviceId(dynamic_common.NewPrimaryDeviceIdentifier())
	generator := generators.NewModifyGenerator(
		dynamic_common.FindByDynamicIdentifier(
			taskID.Id))

	servodContainerBuilder := dynamic_builders.NewContainerBuilder(
		servodId.Id, common.ServoNexus, updater.ServoPath,
		"/tmp/servod", "cros-servod server -server_port 0",
	)
	provisionContainerBuilder := dynamic_builders.NewContainerBuilder(
		taskID.Id, common.CrosProvision, updater.ProvisionPath,
		"/tmp/provisionservice", "foil-provision server -port 0")

	containers := []*api.ContainerRequest{}
	servodContainer := servodContainerBuilder.Build()
	servodContainer.Network = "adb-network"
	// Required for Satlab's Docker TLS daemon.
	tlsVars := []string{"DOCKER_CERT_PATH", "DOCKER_HOST", "DOCKER_TLS_VERIFY"}
	envvars := servodContainer.GetContainer().GetGeneric().Env
	servodContainer.GetContainer().GetGeneric().Env = append(envvars, tlsVars...)

	containers = append(containers, servodContainer)
	container := provisionContainerBuilder.Build()
	container.Network = "adb-network"
	containers = append(containers, container)
	err := generator.AddModification(
		&api.CrosTestRunnerDynamicRequest_Task{
			OrderedContainerRequests: containers,
		},
		map[string]string{
			"orderedContainerRequests": "orderedContainerRequests",
		},
	)
	if err != nil {
		log.Printf("Error while adding modification to provision request, %s", err)
	}

	// Update partnermetadata to the install request
	err = generator.AddModification(
		&api.PartnerMetadata{},
		map[string]string{
			"provision.installRequest.partnerMetadata": "",
		},
	)
	if err != nil {
		log.Printf("Error while adding modification to provision request, %s", err)
	}

	// Update partner account ID information
	err = generator.AddModification(
		&api.DynamicDep{
			Key:   "installRequest.partnerMetadata.accountId",
			Value: "account-id",
		},
		map[string]string{
			"provision.dynamicDeps": "",
		},
	)
	if err != nil {
		log.Printf("Error while adding modification to provision request, %s", err)
	}

	// Update partner GCS bucket information
	err = generator.AddModification(
		&api.DynamicDep{
			Key:   "installRequest.partnerMetadata.partnerGcsBucket",
			Value: "partner-gcs-bucket",
		},
		map[string]string{
			"provision.dynamicDeps": "",
		},
	)
	if err != nil {
		log.Printf("Error while adding modification to provision request, %s", err)
	}

	err = dynamic_updates.AppendUserDefinedDynamicUpdates(&req.SuiteInfo.SuiteMetadata.DynamicUpdates, generator.Generate)
	if err != nil {
		log.Printf("Error while modifying provision request, %s", err)
	}

	if getTestType(req) == common.KernelTestType {
		// TODO: b/396475422 - Update provisioning request to specify kernel artifacts and partitions.
		log.Print("This is a kernel test request!")
	}
}

func updateProvisionInstallPath(req *api.InternalTestplan, updater *ALProvisionRequestUpdater, log *log.Logger) error {
	log.Printf("Updating provision install path...")

	if getTestType(req) == common.KernelTestType {
		if err := updateInstallPathForKernelTest(req); err != nil {
			return fmt.Errorf("Failed to update install path for kernel test: %+v", err)
		}
	}

	suiteInfo := req.GetSuiteInfo()
	if suiteInfo == nil {
		log.Printf("suite Info found nil")
	}
	suiteMetadata := suiteInfo.GetSuiteMetadata()
	if suiteMetadata == nil {
		log.Printf("suite Metadata found nil")
	}

	for _, schedulingUnit := range getAllSchedulingUnitsFromSuiteMetadata(suiteMetadata) {
		updateSchedulingUnit(schedulingUnit, updater, log)
	}
	return nil
}

// getAllSchedulingUnitsFromSuiteMetadata returns a list of all the SchedulingUnits in the SuiteMetadata, including those found in suiteMetadata.SchedulingUnits and in suiteMetadata.SchedulingUnitOptions.
func getAllSchedulingUnitsFromSuiteMetadata(metadata *api.SuiteMetadata) []*api.SchedulingUnit {
	combined := []*api.SchedulingUnit{}
	if units := metadata.GetSchedulingUnits(); units != nil {
		combined = append(combined, units...)
	}
	if options := metadata.GetSchedulingUnitOptions(); options != nil {
		for _, option := range options {
			if units := option.GetSchedulingUnits(); units != nil {
				combined = append(combined, units...)
			}
		}
	}
	return combined
}

// getAllSchedulingUnitsFromInternalTestplan returns a list of all SchedulingUnits in the InternalTestplan, including those found in req.SuiteInfo.SuiteMetadata and in req.TestCases.
func getAllSchedulingUnitsFromInternalTestplan(req *api.InternalTestplan) []*api.SchedulingUnit {
	combined := []*api.SchedulingUnit{}
	if units := getAllSchedulingUnitsFromSuiteMetadata(req.GetSuiteInfo().GetSuiteMetadata()); units != nil {
		combined = append(combined, units...)
	}
	for _, testCase := range req.GetTestCases() {
		for _, option := range testCase.SchedulingUnitOptions {
			if units := option.GetSchedulingUnits(); units != nil {
				combined = append(combined, units...)
			}
		}
	}
	return combined
}

func updateSchedulingUnit(su *api.SchedulingUnit, updater *ALProvisionRequestUpdater, log *log.Logger) {
	gcsPath := su.GetPrimaryTarget().GetSwReq().GetGcsPath()
	if strings.HasPrefix(gcsPath, "android-build") {
		buildId, _ := applyBuildInfoFromInstallPathToTarget(su.GetPrimaryTarget(), gcsPath)
		su.DynamicUpdateLookupTable["buildNumber"] = buildId
		su.DynamicUpdateLookupTable["installPath"] = gcsPath
		return
	}
	// Look up latest for board as not provided in gcs path.
	if su.GetDynamicUpdateLookupTable() == nil {
		log.Printf("dynamic lookup table is nil")
	}
	board, ok := su.GetDynamicUpdateLookupTable()["board"]
	if !ok {
		log.Printf("board not found")
	}
	branch := getBranch(su, log)
	var latestGreenBuild int
	var err error
	if latestGreenBuild, ok = updater.LatestBuildsByBoard[board]; !ok {
		latestGreenBuild, err = androidapi.GetLatestGreenBuildNumber(androidapi.ContainerGce, buildGetReq(board, branch))
		if err != nil {
			log.Printf("Error getting latest green build number: %v", err)
			return
		}
	}
	su.DynamicUpdateLookupTable["buildNumber"] = fmt.Sprint(latestGreenBuild)
	log.Printf("Latest green build number: %d\n", latestGreenBuild)

	log.Println("Setting build target and latest green build number")
	boardTarget := board + "-trunk_staging-userdebug"
	installPath := fmt.Sprintf(
		common.AndroidBuildPrefix+"%s/%s/%s-ota-%s.zip",
		strconv.Itoa(latestGreenBuild), boardTarget, board, strconv.Itoa(latestGreenBuild))
	log.Printf("InstallPath value: %s", installPath)
	su.DynamicUpdateLookupTable["installPath"] = installPath
	su.GetPrimaryTarget().GetSwReq().GcsPath = installPath
	applyBuildInfoFromInstallPathToTarget(su.GetPrimaryTarget(), installPath)
}

// applyBuildInfoFromInstallPathToTarget extracts the buildId and buildTarget
// from the provided installPath and applies their values into the target's
// software request key values.
func applyBuildInfoFromInstallPathToTarget(target *api.Target, installPath string) (buildId, buildTarget string) {
	trimmedPath := strings.TrimPrefix(installPath, common.AndroidBuildPrefix)
	splitPath := strings.Split(trimmedPath, "/")
	if len(splitPath) < 2 {
		log.Printf("Warning: could not extract buildId and buildTarget from installPath")
		return
	}
	// Indexes 0 and 1 correspond to buildId and buildTarget.
	buildId, buildTarget = splitPath[0], splitPath[1]
	target.GetSwReq().KeyValues = append(target.GetSwReq().KeyValues, []*api.KeyValue{
		{
			Key:   "al_build_id",
			Value: buildId,
		},
		{
			Key:   "al_build_target",
			Value: buildTarget,
		},
	}...)
	return
}

func buildGetReq(board string, branch string) androidapi.BuildGetRequest {
	return androidapi.BuildGetRequest{
		BuildType:   "submitted",
		Board:       board,
		MaxResults:  "1",
		Branch:      branch,
		SortingType: "creationTimestamp",
		Successful:  "true",
	}
}

func getBranch(su *api.SchedulingUnit, log *log.Logger) string {
	kvs := su.GetPrimaryTarget().GetSwReq().GetKeyValues()
	if kvs == nil {
		log.Printf("KeyValues found nil")
	}
	for _, kv := range kvs {
		if kv.Key == commonbuilders.ChromeosBuildGcsBucket && kv.Value != commonbuilders.DefaultChromeosBuildGcsBucket {
			return PDKBranch
		}
	}
	return DefaultBranch
}

// getTestType returns the test-type argument from the test request's ExecutionMetadata.
// If no test-type could be found, assume it's an OS test by default.
func getTestType(req *api.InternalTestplan) common.TestType {
	const defaultTestType = common.OSTestType
	args := req.GetSuiteInfo().GetSuiteMetadata().GetExecutionMetadata().GetArgs()
	if args == nil {
		log.Printf("InternalTestplan did not contain args: %+v. Defaulting to test-type %s.", req, defaultTestType)
		return defaultTestType
	}
	for _, arg := range args {
		if arg.GetFlag() != "test-type" {
			continue
		}
		switch arg.GetValue() {
		case string(common.OSTestType):
			return common.OSTestType
		case string(common.KernelTestType):
			return common.KernelTestType
		default:
			log.Printf("Unsure how to parse test-type arg: %s. Defaulting to %s.", arg.GetValue(), defaultTestType)
			return defaultTestType
		}
	}
	log.Printf("No test-type argument found in args: %+v. Defaulting to %s.", args, defaultTestType)
	return defaultTestType
}

// updateInstallPathForKernelTest updates the provisioning image path if the test plan is for kernel tests.
// This step is necessary because for most AL tests, the primary build is the AL OS build, so the standard provision filter sets the image path with artifacts from the primary build.
// But in kernel tests, the primary build is the kernel build, so the image path needs to be updated.
func updateInstallPathForKernelTest(req *api.InternalTestplan) error {
	// Fetch necessary info from the executionMetadata args.
	kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget := "", "", "", ""
	if args := req.GetSuiteInfo().GetSuiteMetadata().GetExecutionMetadata().GetArgs(); args == nil {
		return fmt.Errorf("Testplan for kernel tests contained no args: %+v", req)
	} else {
		for _, arg := range args {
			switch arg.GetFlag() {
			case "kernel_build":
				kernelBuildID = arg.GetValue()
			case "kernel_target":
				kernelBuildTarget = arg.GetValue()
			case "build_id":
				osBuildID = arg.GetValue()
			case "build_target":
				osBuildTarget = arg.GetValue()
			}
		}
		if kernelBuildID == "" || kernelBuildTarget == "" || osBuildID == "" || osBuildTarget == "" {
			return fmt.Errorf("Testplan args did not contain all required info for kernel tests: kernel_build_id=%s, kernel_target=%s, build_id=%s, build_target=%s, args=%+v", kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget, args)
		}
	}

	for _, su := range getAllSchedulingUnitsFromInternalTestplan(req) {
		if installPath := su.GetPrimaryTarget().GetSwReq().GetGcsPath(); installPath != "" {
			su.GetPrimaryTarget().GetSwReq().GcsPath = getFixedInstallPathForKernelTest(installPath, kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget)
		}
		if installPath := su.GetDynamicUpdateLookupTable()["installPath"]; installPath != "" {
			su.GetDynamicUpdateLookupTable()["installPath"] = getFixedInstallPathForKernelTest(installPath, kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget)
		}
		for _, provisionInfo := range su.GetPrimaryTarget().GetSwarmingDef().GetProvisionInfo() {
			if installPath := provisionInfo.GetInstallRequest().GetImagePath().GetPath(); installPath != "" {
				provisionInfo.GetInstallRequest().GetImagePath().Path = getFixedInstallPathForKernelTest(installPath, kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget)
			}
			installPath := provisionInfo.GetInstallRequest().GetImagePath().GetPath()
			installPath = strings.ReplaceAll(installPath, kernelBuildID, osBuildID)
			installPath = strings.ReplaceAll(installPath, kernelBuildTarget, osBuildTarget)
			provisionInfo.GetInstallRequest().GetImagePath().Path = installPath
		}
	}
	return nil
}

// getFixedInstallPathForKernelTest updates installPath by replacing the kernel build ID and build target with the OS build IDs and build target.
// When kernel tests come into the al-provision-filter, their installPath references the kernel build's ID and target, which is not suitable for an OS artifact.
// Example incoming installPath: "android-build/build_explorer/artifacts_list/13196763/brya_device_x86_64/brya-ota-13196763.zip".
func getFixedInstallPathForKernelTest(installPath, kernelBuildID, kernelBuildTarget, osBuildID, osBuildTarget string) string {
	installPath = strings.ReplaceAll(installPath, kernelBuildID, osBuildID)
	installPath = strings.ReplaceAll(installPath, kernelBuildTarget, osBuildTarget)
	return installPath
}
