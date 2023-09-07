// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	testapi_metadata "go.chromium.org/chromiumos/config/go/test/api/metadata"
	"go.chromium.org/chromiumos/config/go/test/artifact"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"google.golang.org/protobuf/types/known/anypb"
)

func TranslateCftRequestToCrosTestRunnerRequest(cft *skylab_test_runner.CFTTestRequest) *skylab_test_runner.CrosTestRunnerRequest {
	res := &skylab_test_runner.CrosTestRunnerRequest{}
	buildMode := &skylab_test_runner.BuildMode{
		ParentBuildId:    cft.GetParentBuildId(),
		ParentRequestUid: cft.GetParentRequestUid(),
	}
	params := &skylab_test_runner.CrosTestRunnerParams{
		Keyvals:           cft.GetAutotestKeyvals(),
		ContainerMetadata: cft.GetContainerMetadata(),
		TestSuites:        cft.GetTestSuites(),
	}

	orderedTasks := []*skylab_test_runner.CrosTestRunnerRequest_Task{}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipStartingDutService() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			{
				DynamicIdentifier: "cros-dut-primary",
				Container: &api.Template{
					Container: &api.Template_CrosDut{
						CrosDut: &api.CrosDutTemplate{},
					},
				},
				ContainerImageKey: "cros-dut",
				DynamicDeps: []*skylab_test_runner.DynamicDep{
					{
						Key:   "crosDut.cacheServer",
						Value: "primaryDevice.dut.cacheServer.address",
					},
					{
						Key:   "crosDut.dutAddress",
						Value: "primaryDevice.dutServer",
					},
				},
			},
		}

		orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
			OrderedContainerRequests: containerRequests,
		})
	}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipProvision() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			{
				DynamicIdentifier: "cros-provision",
				Container: &api.Template{
					Container: &api.Template_CrosProvision{
						CrosProvision: &api.CrosProvisionTemplate{
							InputRequest: &api.CrosProvisionRequest{},
						},
					},
				},
				ContainerImageKey: "cros-provision",
				DynamicDeps: []*skylab_test_runner.DynamicDep{
					{
						Key:   "crosProvision.inputRequest.dut",
						Value: "primaryDevice.dut",
					},
					{
						Key:   "crosProvision.inputRequest.dutServer",
						Value: "cros-dut-primary",
					},
				},
			},
		}

		provisionMetadata, _ := anypb.New(&api.CrOSProvisionMetadata{})
		orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
			OrderedContainerRequests: containerRequests,
			Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Provision{
				Provision: &skylab_test_runner.ProvisionRequest{
					ServiceAddress: &labapi.IpEndpoint{},
					InstallRequest: &api.InstallRequest{
						ImagePath:     cft.GetPrimaryDut().GetProvisionState().GetSystemImage().GetSystemImagePath(),
						PreventReboot: false,
						Metadata:      provisionMetadata,
					},
					DynamicDeps: []*skylab_test_runner.DynamicDep{
						{
							Key:   "serviceAddress",
							Value: "cros-provision",
						},
					},
					Target: "primaryDevice",
				},
			},
		})
	}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipTestExecution() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			{
				DynamicIdentifier: "cros-test",
				Container: &api.Template{
					Container: &api.Template_CrosTest{
						CrosTest: &api.CrosTestTemplate{},
					},
				},
				ContainerImageKey: "cros-test",
			},
		}

		orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
			OrderedContainerRequests: containerRequests,
			Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Test{
				Test: &skylab_test_runner.TestRequest{
					ServiceAddress: &labapi.IpEndpoint{},
					TestRequest:    &api.CrosTestRequest{},
					DynamicDeps: []*skylab_test_runner.DynamicDep{
						{
							Key:   "serviceAddress",
							Value: "cros-test",
						},
						{
							Key:   "testRequest.testSuites",
							Value: "req.params.testSuites",
						},
						{
							Key:   "testRequest.primary",
							Value: "primaryDevice",
						},
						{
							Key:   "testRequest.companions",
							Value: "companionDevices",
						},
					},
				},
			},
		})
	}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipAllResultPublish() {
		if !cft.GetStepsConfig().GetHwTestConfig().GetSkipRdbPublish() {
			containerRequests := []*skylab_test_runner.ContainerRequest{
				{
					DynamicIdentifier: "rdb-publish",
					Container: &api.Template{
						Container: &api.Template_CrosPublish{
							CrosPublish: &api.CrosPublishTemplate{
								PublishType: api.CrosPublishTemplate_PUBLISH_RDB,
							},
						},
					},
					ContainerImageKey: "cros-publish",
				},
			}

			rdpPublishMetadata, _ := anypb.New(&testapi_metadata.PublishRdbMetadata{
				Sources: &testapi_metadata.PublishRdbMetadata_Sources{
					GsPath:            cft.GetPrimaryDut().GetProvisionState().GetSystemImage().GetSystemImagePath().Path + SourceMetadataPath,
					IsDeploymentDirty: cft.GetPrimaryDut().GetProvisionState().GetFirmware() != nil || len(cft.GetPrimaryDut().GetProvisionState().GetPackages()) > 0,
				},
				TestResult: &artifact.TestResult{},
			})
			orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
				OrderedContainerRequests: containerRequests,
				Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Publish{
					Publish: &skylab_test_runner.PublishRequest{
						ServiceAddress: &labapi.IpEndpoint{},
						PublishRequest: &api.PublishRequest{
							ArtifactDirPath: &_go.StoragePath{
								HostType: _go.StoragePath_LOCAL,
								Path:     "/tmp/rdb-publish-test-artifacts/",
							},
							Metadata: rdpPublishMetadata,
						},
						DynamicDeps: []*skylab_test_runner.DynamicDep{
							{
								Key:   "serviceAddress",
								Value: "rdb-publish",
							},
							{
								Key:   "publishRequest.metadata.currentInvocationId",
								Value: "invocation-id",
							},
							{
								Key:   "publishRequest.metadata.stainlessUrl",
								Value: "stainless-url",
							},
							{
								Key:   "publishRequest.metadata.testResult",
								Value: "rdb-test-result",
							},
						},
					},
				},
			})
		}

		if !cft.GetStepsConfig().GetHwTestConfig().GetSkipGcsPublish() {
			gcsPublishMetadata, _ := anypb.New(&api.PublishGcsMetadata{
				GcsPath: &_go.StoragePath{
					HostType: _go.StoragePath_GS,
				},
			})
			containerRequests := []*skylab_test_runner.ContainerRequest{
				{
					DynamicIdentifier: "gcs-publish",
					Container: &api.Template{
						Container: &api.Template_CrosPublish{
							CrosPublish: &api.CrosPublishTemplate{
								PublishType: api.CrosPublishTemplate_PUBLISH_GCS,
							},
						},
					},
					ContainerImageKey: "cros-publish",
					DynamicDeps: []*skylab_test_runner.DynamicDep{
						{
							Key:   "crosPublish.publishSrcDir",
							Value: "env-TEMPDIR",
						},
					},
				},
			}

			orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
				Required:                 true,
				OrderedContainerRequests: containerRequests,
				Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Publish{
					Publish: &skylab_test_runner.PublishRequest{
						ServiceAddress: &labapi.IpEndpoint{},
						PublishRequest: &api.PublishRequest{
							ArtifactDirPath: &_go.StoragePath{
								HostType: _go.StoragePath_LOCAL,
								Path:     GcsPublishTestArtifactsDir},
							Metadata: gcsPublishMetadata,
						},
						DynamicDeps: []*skylab_test_runner.DynamicDep{
							{
								Key:   "serviceAddress",
								Value: "gcs-publish",
							},
							{
								Key:   "publishRequest.metadata.gcsPath.path",
								Value: "gcs-url",
							},
						},
					},
				},
			})
		}

		if cft.GetStepsConfig().GetHwTestConfig().GetRunCpconPublish() {
			containerRequests := []*skylab_test_runner.ContainerRequest{
				{
					DynamicIdentifier: "cpcon-publish",
					Container: &api.Template{
						Container: &api.Template_CrosPublish{
							CrosPublish: &api.CrosPublishTemplate{
								PublishType: api.CrosPublishTemplate_PUBLISH_CPCON,
							},
						},
					},
					ContainerImageKey: "cros-publish",
				},
			}

			cpconMetadata, _ := anypb.New(&api.PublishTkoMetadata{})
			orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
				Required:                 true,
				OrderedContainerRequests: containerRequests,
				Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Publish{
					Publish: &skylab_test_runner.PublishRequest{
						ServiceAddress: &labapi.IpEndpoint{},
						PublishRequest: &api.PublishRequest{
							ArtifactDirPath: &_go.StoragePath{
								HostType: _go.StoragePath_LOCAL,
								Path:     CpconPublishTestArtifactsDir},
							Metadata: cpconMetadata,
						},
						DynamicDeps: []*skylab_test_runner.DynamicDep{
							{
								Key:   "serviceAddress",
								Value: "cpcon-publish",
							},
							{
								Key:   "publishRequest.metadata.jobName",
								Value: "jobname",
							},
						},
					},
				},
			})
		}
	}

	res.StartRequest = &skylab_test_runner.CrosTestRunnerRequest_Build{Build: buildMode}
	res.Params = params
	res.OrderedTasks = orderedTasks
	return res
}
