// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/builders"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/common"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/generators"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/helpers"
)

const (
	LSNexus            = "lsnexus"
	LSNexusArtifactDir = "/tmp/lsnexus"
	LSNexusArgs        = "server -port 0"
)

var (
	// LSNexus lookup keys.
	LSNexusGcsPath     = helpers.LookupKey("ashChromeGcsPath")
	LSNexusBuildOutput = helpers.LookupKey("ashChromeBuildOutput")
)

type LSNexusLookupValues struct {
	LSNexusGcsPath        string
	LSNexusBuildOutputDir string
}

type DynamicLSNexusHelper struct {
	count int
}

func NewDynamicLSNexusHelper() *DynamicLSNexusHelper {
	return &DynamicLSNexusHelper{count: 0}
}

// GenerateLSNexusRequest creates a dynamic lsnexus request for chromeos devices.
func (DH *DynamicLSNexusHelper) GenerateLSNexusRequest(req *api.InternalTestplan,
	swarmingDef *api.SwarmingDefinition, swReq *api.LegacySW, isPrimary bool) error {
	deviceID := common.NewPrimaryDeviceIdentifier()
	if DH.count > 0 {
		deviceID = common.NewCompanionDeviceIdentifier(helpers.Board.WithIndex(DH.count).AsPlaceholder())
	}
	taskID := common.NewTaskIdentifier(LSNexus).AddDeviceId(deviceID)
	containers := []*api.ContainerRequest{
		newLSNexusContainer(taskID, swarmingDef).Build(),
	}
	generator := generators.NewModifyGenerator(
		common.FindByDynamicIdentifier(
			taskID.Id))

	if err := generator.AddModification(
		&api.CrosTestRunnerDynamicRequest_Task{
			OrderedContainerRequests: containers,
		},
		map[string]string{
			"orderedContainerRequests": "orderedContainerRequests",
		},
	); err != nil {
		return fmt.Errorf("error while adding modification to lsnexus request, %w", err)
	}
	DH.count += 1

	return nil
}

// newLSNexusContainer creates a default generic container
// to run the lsnexus container.
func newLSNexusContainer(taskID *common.TaskIdentifier, swarmingDef *api.SwarmingDefinition) *builders.ContainerBuilder {
	lsnexusArgs := []string{LSNexusArgs}
	board := swarmingDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget()
	if board != "" {
		lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-board %s", board))
	}
	model := swarmingDef.GetDutInfo().GetChromeos().GetDutModel().GetModelName()
	if model != "" {
		lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-model %s", model))
	}
	pools := swarmingDef.GetDutInfo().GetPools()
	if len(pools) > 0 {
		lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-pools %s", strings.Join(pools, ",")))
	}
	servodSerial := swarmingDef.GetDutInfo().GetChromeos().GetServo().GetSerial()
	if servodSerial != "" {
		lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-servod_serial %s", servodSerial))
	}
	servodContainer := swarmingDef.GetDutInfo().GetChromeos().GetServo().GetContainerName()
	if servodContainer != "" {
		lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-servod_container %s", servodContainer))
	}
	servodPort := swarmingDef.GetDutInfo().GetChromeos().GetServo().GetServodAddress().GetPort()
	lsnexusArgs = append(lsnexusArgs, fmt.Sprintf("-servod_port %d", servodPort))
	container := builders.NewContainerBuilder(
		taskID.Id, LSNexus, "",
		LSNexusArtifactDir,
		fmt.Sprintf("%s %s", LSNexus, strings.Join(lsnexusArgs, " ")),
	)
	return container
}
