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

func GenerateDynamicUpdates(req *api.InternalTestplan, apu *ANTSPublishUpdater, log *log.Logger) error {
	modifyAntsPublishRequest(req, apu, log)
	return nil
}

func modifyAntsPublishRequest(req *testapi.InternalTestplan, apu *ANTSPublishUpdater, log *log.Logger) {
	log.Println("Modifying ants publish request")
	antsContainerBuilder := builders.NewContainerBuilder(
		"ants-publish",      //  ContainerID, is this the ants-publish container that will recieve the publish request
		"",                  //  ContainerImageKey
		apu.TestPath,        //	 Container ImagePath
		"/tmp/ants-publish", //  ContainerArtifactDir
		"ants-publish server -port 0",
	)

	publishMetadata, _ := anypb.New(&antsmetadata.PublishAntsMetadata{})
	dynamicDeps := []*testapi.DynamicDep{
		{
			Key:   dynamic_common.ServiceAddress,
			Value: antsContainerBuilder.ContainerId,
		},
		{
			Key:   "publishRequest.metadata.antsInvocationId",
			Value: "ants-invocation-id",
		},
		{
			Key:   "publishRequest.metadata.parentWorkUnitId",
			Value: "parent-workunti-id",
		},
		{
			Key:   "publishRequest.metadata.accountId",
			Value: "account-id",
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
		dynamic_common.AppendTaskWrapper(dynamic_common.FindLast(testapi.FocalTaskFinder_TEST))) //  Post gcs_publish task

	err := dynamic_updates.AppendUserDefinedDynamicUpdates(&req.SuiteInfo.SuiteMetadata.DynamicUpdates, generator.Generate)
	if err != nil {
		log.Printf("Error while modifying provision request, %s", err)
	}
}
