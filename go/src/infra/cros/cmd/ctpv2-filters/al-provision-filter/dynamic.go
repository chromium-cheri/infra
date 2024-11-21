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
	dynamic_helpers "go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/helpers"

	androidapi "infra/cros/cmd/common_lib/android_api"
	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/common_builders"
)

var (
	DefaultBranch = "git_main-al-dev"
	PDKBranch     = "partner-brya-temp-main-al-dev-fs"
)

// GenerateDynamicProvisionUpdates generates and updates the provision components of the request
func GenerateDynamicProvisionUpdates(req *api.InternalTestplan, updater *ALProvisionRequestUpdater, log *log.Logger) error {
	firstSU := req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnits()[0]
	targets := append([]*api.Target{firstSU.GetPrimaryTarget()}, firstSU.GetCompanionTargets()...)
	for i := range targets {
		modifyProvisionRequest(req, updater, log, i)
	}

	updateProvisionInstallPaths(log, req, updater)
	return nil
}

func modifyProvisionRequest(req *api.InternalTestplan, updater *ALProvisionRequestUpdater, log *log.Logger, targetPos int) {
	log.Printf("Adding AL provisioning dynamic updates...")
	if updater.ProvisionPath == "" {
		return
	}

	deviceID := dynamic_common.NewPrimaryDeviceIdentifier()
	if targetPos > 0 {
		deviceID = dynamic_common.NewCompanionDeviceIdentifier(dynamic_helpers.Board.WithIndex(targetPos).AsPlaceholder())
	}
	servodID := dynamic_common.NewTaskIdentifier(common.ServoNexus).AddDeviceId(deviceID)
	taskID := dynamic_common.NewTaskIdentifier(common.CrosProvision).AddDeviceId(deviceID)
	generator := generators.NewModifyGenerator(
		dynamic_common.FindByDynamicIdentifier(
			taskID.Id))

	servodContainerBuilder := dynamic_builders.NewContainerBuilder(
		servodID.Id, common.ServoNexus, updater.ServoPath,
		"/tmp/servod", "cros-servod server -server_port 0",
	)
	provisionContainerBuilder := dynamic_builders.NewContainerBuilder(
		taskID.Id, common.CrosProvision, updater.ProvisionPath,
		"/tmp/provisionservice", "foil-provision server -port 0")

	containers := []*api.ContainerRequest{}
	servodContainer := servodContainerBuilder.Build()
	servodContainer.Network = "adb-network"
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
}

func updateProvisionInstallPaths(log *log.Logger, req *api.InternalTestplan, updater *ALProvisionRequestUpdater) {
	log.Printf("Updating provision install path...")

	suiteInfo := req.GetSuiteInfo()
	if suiteInfo == nil {
		log.Printf("suite Info found nil")
	}
	suiteMetadata := suiteInfo.GetSuiteMetadata()
	if suiteMetadata == nil {
		log.Printf("suite Metadata found nil")
	}
	schedulingUnits := suiteMetadata.GetSchedulingUnits()
	if schedulingUnits == nil {
		log.Printf("scheduling Units found nil")
	}
	for _, su := range schedulingUnits {
		targets := append([]*api.Target{su.GetPrimaryTarget()}, su.GetCompanionTargets()...)
		for i, target := range targets {
			branch := getBranch(target, log)
			board, ok := su.GetDynamicUpdateLookupTable()[dynamic_helpers.Board.WithIndex(i).AsKey()]
			if !ok {
				log.Printf("board not found")
			}
			installPath, buildNumber := updateProvisionInstallPath(log, updater, board, branch, target)
			if installPath == "" || buildNumber == "" {
				continue
			}
			target.GetSwReq().GcsPath = installPath
			su.DynamicUpdateLookupTable[dynamic_helpers.LookupKey("buildNumber").WithIndex(i).AsKey()] = buildNumber
			su.DynamicUpdateLookupTable[dynamic_helpers.InstallPath.WithIndex(i).AsKey()] = installPath
			applyBuildInfoFromInstallPathToTarget(target, installPath)
		}
	}
}

func updateProvisionInstallPath(log *log.Logger, updater *ALProvisionRequestUpdater, board, branch string, target *api.Target) (installPath, buildNumber string) {
	gcsPath := target.GetSwReq().GetGcsPath()
	if strings.HasPrefix(gcsPath, "android-build") {
		return gcsPath, parseBuildNumber(gcsPath)
	}

	var latestGreenBuild int
	var err error
	var ok bool
	if latestGreenBuild, ok = updater.LatestBuildsByBoard[board]; !ok {
		latestGreenBuild, err = androidapi.GetLatestGreenBuildNumber(androidapi.CONTAINER_GCE, buildGetReq(board, branch))
		if err != nil {
			log.Printf("Error getting latest green build number: %v", err)
			return
		}
	}
	log.Printf("Latest green build number: %d\n", latestGreenBuild)
	log.Println("Setting build target and latest green build number")
	boardTarget := board + "-trunk_staging-userdebug"
	installPath = fmt.Sprintf(
		common.AndroidBuildPrefix+"%s/%s/%s-ota-%s.zip",
		strconv.Itoa(latestGreenBuild), boardTarget, board, strconv.Itoa(latestGreenBuild))
	log.Printf("InstallPath value: %s", installPath)
	return installPath, strconv.Itoa(latestGreenBuild)
}

func parseBuildNumber(androidInstallPath string) string {
	splitBySlash := strings.Split(androidInstallPath, "/")
	zipFileString := splitBySlash[len(splitBySlash)-1]
	splitByDash := strings.Split(zipFileString, "-")
	buildNumber := strings.TrimSuffix(splitByDash[len(splitByDash)-1], ".zip")
	return buildNumber
}

// applyBuildInfoFromInstallPathToTarget extracts the buildId and buildTarget
// from the provided installPath and applies their values into the target's
// software request key values.
func applyBuildInfoFromInstallPathToTarget(target *api.Target, installPath string) {
	trimmedPath := strings.TrimPrefix(installPath, common.AndroidBuildPrefix)
	splitPath := strings.Split(trimmedPath, "/")
	if len(splitPath) < 2 {
		log.Printf("Warning: could not extract buildId and buildTarget from installPath")
		return
	}
	// Indexes 0 and 1 correspond to buildId and buildTarget.
	buildId, buildTarget := splitPath[0], splitPath[1]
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

func getBranch(target *api.Target, log *log.Logger) string {
	kvs := target.GetSwReq().GetKeyValues()
	if kvs == nil {
		log.Printf("KeyValues found nil")
	}
	for _, kv := range kvs {
		if kv.Key == common_builders.ChromeosBuildGcsBucket && kv.Value != common_builders.DefaultChromeosBuildGcsBucket {
			return PDKBranch
		}
	}
	return DefaultBranch
}
