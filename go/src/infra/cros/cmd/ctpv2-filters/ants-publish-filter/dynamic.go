// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"log"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	antsmetadata "go.chromium.org/chromiumos/config/go/test/api/metadata"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/builders"
	dynamic_common "go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/common"
	"go.chromium.org/chromiumos/test/ctpv2/common/dynamic_updates/generators"
	"google.golang.org/protobuf/types/known/anypb"
)

func GenerateDynamicUpdates(req *api.InternalTestplan, updater *ANTSPublishUpdater, log *log.Logger) error {
	modifyAntsPublishRequest(req, log)
	return nil
}

func modifyAntsPublishRequest(req *testapi.InternalTestplan, log *log.Logger) {
	log.Println("Modifying ants publish request")
	antsContainerBuilder := builders.NewContainerBuilder(
		"ants-publish",      //  ContainerID
		"ants-publish",      //  ContainerImageKey
		"",                  //Container ImagePath
		"/tmp/ants-publish", //  ContainerArtifactDir
		"ants-publish server -port 0",
	)
	dep := map[string]string{
		"publishRequest.metadata.invocationId": "invocation-id",
	}
	antsContainerBuilder.SetDynamicDeps(dep)
	publishMetadata, _ := anypb.New(&antsmetadata.PublishAntsMetadata{})
	dynamicDeps := []*testapi.DynamicDep{
		{
			Key:   dynamic_common.ServiceAddress,
			Value: antsContainerBuilder.ContainerId,
		},
	}
	dynamicIdentifier := "ants-publish"

	//  Generate the insertion generator
	generator := generators.NewInsertGenerator()
	generator.AddInsertion(
		&testapi.CrosTestRunnerDynamicRequest_Task{
			OrderedContainerRequests: []*testapi.ContainerRequest{
				antsContainerBuilder.Build(),
			},
			Task: &testapi.CrosTestRunnerDynamicRequest_Task_Publish{
				Publish: &testapi.PublishTask{
					ServiceAddress: &labapi.IpEndpoint{},
					PublishRequest: &testapi.PublishRequest{
						Metadata: publishMetadata,
					},
					DynamicDeps:       dynamicDeps,
					DynamicIdentifier: dynamicIdentifier,
				},
			},
		},
		dynamic_common.AppendTaskWrapper(dynamic_common.FindFirst(testapi.FocalTaskFinder_PROVISION)))

	err := dynamic_updates.AppendUserDefinedDynamicUpdates(&req.SuiteInfo.SuiteMetadata.DynamicUpdates, generator.Generate)
	if err != nil {
		log.Printf("Error while modifying provision request, %s", err)
	}
}
