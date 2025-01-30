// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"log"
	"strconv"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/builders"
	dynamic_common "go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/common"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/generators"
)

const (
	alRunKey = "is_al_run"
)

func suiteExecutionMetadataArgValue(req *api.InternalTestplan, flag string) string {
	for _, arg := range req.GetSuiteInfo().GetSuiteMetadata().GetExecutionMetadata().GetArgs() {
		if strings.EqualFold(arg.GetFlag(), flag) {
			return arg.GetValue()
		}
	}
	return ""
}

func isAlRun(req *api.InternalTestplan) bool {
	alRunValue := suiteExecutionMetadataArgValue(req, alRunKey)
	if alRunValue == "" {
		return false
	}
	alRun, err := strconv.ParseBool(alRunValue)
	if err != nil {
		log.Printf("Unable to get value of %s due to: %q, defaulting to false", alRunKey, err)
		return false
	}
	return alRun
}

// GenerateDynamicUpdates appends the task to launch the container.
func GenerateDynamicUpdates(req *api.InternalTestplan, gcu *GenericContainerUpdater, log *log.Logger) error {
	containerBuilder := builders.NewContainerBuilder(
		gcu.ContainerName,         //  ContainerID
		gcu.ContainerName,         //  ContainerImageKey
		gcu.ContainerPath,         //  Container ImagePath
		"/tmp/"+gcu.ContainerName, //  ContainerArtifactDir
		gcu.ContainerRunCmd,       // Cmd
	)

	// Mount any additional volumes.
	if gcu.Volumes != "" {
		for _, vol := range strings.Split(gcu.Volumes, ",") {
			containerBuilder.DynamicDeps = append(containerBuilder.DynamicDeps,
				&api.DynamicDep{
					Key:   "generic.additionalVolumes",
					Value: vol,
				},
			)
		}
	}

	// If using AL, then switch network to adb.
	if isAlRun(req) {
		log.Printf("AL run detected")
		containerBuilder.DynamicDeps = append(containerBuilder.DynamicDeps,
			&api.DynamicDep{
				Key:   "generic.network",
				Value: "adb-network",
			},
		)
	}

	task := &api.CrosTestRunnerDynamicRequest_Task{
		OrderedContainerRequests: []*api.ContainerRequest{
			containerBuilder.Build(),
		},
		Task: &api.CrosTestRunnerDynamicRequest_Task_PreTest{
			PreTest: &api.PreTestTask{
				DynamicIdentifier: gcu.ContainerName,
				ServiceAddress:    &labapi.IpEndpoint{},
				DynamicDeps: []*api.DynamicDep{
					{
						Key:   dynamic_common.ServiceAddress,
						Value: gcu.ContainerName,
					},
				},
			},
		},
		Required: true,
	}

	log.Printf("appending task: %v", task)
	generator := generators.NewInsertGenerator()
	generator.AddInsertion(
		task,
		dynamic_common.PrependTaskWrapper(dynamic_common.FindFirst(api.FocalTaskFinder_TEST)))

	return dynamic_updates.AppendUserDefinedDynamicUpdates(&req.SuiteInfo.SuiteMetadata.DynamicUpdates, generator.Generate)
}
