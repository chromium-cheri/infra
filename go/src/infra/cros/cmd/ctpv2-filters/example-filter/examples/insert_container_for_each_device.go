// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package examples

import (
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/builders"
	dynamiccommon "go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/common"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/generators"
	dynamichelpers "go.chromium.org/infra/cros/cmd/ctpv2-filters/common/dynamic_updates/helpers"
)

// InsertContainerForEachDevice will insert a generic container for each chromeos/AL device.
//
// For each device within the first scheduling unit, create a new test runner task and
// prepend it to the beginning of the task list.
func InsertContainerForEachDevice(req *api.InternalTestplan) {
	targetOptions := req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnitOptions()
	if len(targetOptions) == 0 || len(targetOptions[0].GetSchedulingUnits()) == 0 {
		return
	}
	// Select the first scheduling unit.
	// Assumption is that each scheduling unit option has the same number of targets,
	// primary and companions.
	firstSchedulingUnit := targetOptions[0].GetSchedulingUnits()[0]

	containers := []*api.ContainerRequest{}
	count := 0
	for _, target := range append(
		[]*api.Target{firstSchedulingUnit.GetPrimaryTarget()},
		firstSchedulingUnit.GetCompanionTargets()...) {

		container := CreateContainerForDevice(target, &count)
		if container != nil {
			containers = append(containers, container)
		}
	}

	// Add the containers to the beginning of the test runner execution.
	containersTask := &api.CrosTestRunnerDynamicRequest_Task{
		OrderedContainerRequests: containers,
		// Provide a Generic Task with a dynamic identifier to ensure
		// it is findable by other filters.
		// Example: If VMs cannot run this filter, then VMs need to set
		// a secondary dynamic update that removes this task for VM targets,
		// and this requires knowing the dynamic identifier of this task.
		Task: &api.CrosTestRunnerDynamicRequest_Task_Generic{
			Generic: &api.GenericTask{
				DynamicIdentifier: "inserted_containers",
			},
		},
		Required: true,
	}

	insertAt := dynamiccommon.PrependTaskWrapper(dynamiccommon.FindBeginning())

	generator := generators.NewInsertGenerator()
	generator.AddInsertion(containersTask, insertAt)
}

// CreateContainerForDevice will create a container for Chromeos devices.
// The container will be marked with the identifier of the device it corresponds to.
func CreateContainerForDevice(target *api.Target, count *int) *api.ContainerRequest {
	swarmingDef := target.GetSwarmingDef()
	// Only produce container requests on chromeos devices.
	// FYI: AL devices are still marked as Dut_Chromeos.
	switch swarmingDef.GetDutInfo().GetDutType().(type) {
	case *labapi.Dut_Chromeos:
		deviceIdentifer := dynamiccommon.NewPrimaryDeviceIdentifier()
		if *count > 0 {
			deviceIdentifer = dynamiccommon.NewCompanionDeviceIdentifier(dynamichelpers.Board.WithIndex(*count).AsPlaceholder())
		}

		*count++
		containerId := dynamiccommon.NewTaskIdentifier("inserted_container").AddDeviceId(deviceIdentifer).Id
		containerBuilder := builders.NewContainerBuilder(
			containerId,                         // ContainerID
			"",                                  // ContainerImageKey
			"path-to-pull-container",            // Container ImagePath
			fmt.Sprintf("/tmo/%s", containerId), // ContainerArtifactDir
			"binaryName server -port 0",         // Cmd
		)
		return containerBuilder.Build()
	}
	return nil
}
