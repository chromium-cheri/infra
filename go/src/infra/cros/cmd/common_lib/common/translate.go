// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"fmt"
	"strings"

	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	testapi_metadata "go.chromium.org/chromiumos/config/go/test/api/metadata"
	"go.chromium.org/chromiumos/config/go/test/artifact"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"google.golang.org/protobuf/types/known/anypb"
)

// Translates a CftTestRequest into a CrosTestRunnerRequest.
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

	if _, ok := params.Keyvals["build_target"]; !ok {
		params.Keyvals["build_target"] = cft.GetPrimaryDut().GetContainerMetadataKey()
	}
	if cft.GetPrimaryDut() != nil {
		params.Keyvals["primary-board"] = cft.GetPrimaryDut().GetDutModel().GetBuildTarget()
	}
	companionBoards := []string{}
	for _, companion := range cft.GetCompanionDuts() {
		companionBoards = append(companionBoards, companion.GetDutModel().GetBuildTarget())
	}
	params.Keyvals["companion-boards"] = strings.Join(companionBoards, ",")

	orderedTasks := []*skylab_test_runner.CrosTestRunnerRequest_Task{}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipStartingDutService() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			BuildCrosDutRequest(PrimaryDevice),
		}

		orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
			OrderedContainerRequests: containerRequests,
		})
	}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipProvision() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			BuildProvisionContainerRequest(PrimaryDevice, IsAndroidProvisionState(cft.GetPrimaryDut().GetProvisionState())),
		}

		orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
			OrderedContainerRequests: containerRequests,
			Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Provision{
				Provision: BuildProvisionRequest(PrimaryDevice, cft.GetPrimaryDut()),
			},
		})
	}

	deviceIds := map[string]struct{}{}
	for _, dut := range cft.GetCompanionDuts() {
		deviceId := "companionDevice_" + dut.GetDutModel().GetBuildTarget()
		if _, ok := deviceIds[deviceId]; ok {
			// deviceId already exists, try postfixing
			postfix := 2
			for {
				if _, ok := deviceIds[fmt.Sprintf("%s_%d", deviceId, postfix)]; !ok {
					deviceId = fmt.Sprintf("%s_%d", deviceId, postfix)
					break
				}
				postfix += 1
			}
		}
		deviceIds[deviceId] = struct{}{}
		if !cft.GetStepsConfig().GetHwTestConfig().GetSkipStartingDutService() {
			containerRequests := []*skylab_test_runner.ContainerRequest{
				BuildCrosDutRequest(deviceId),
			}

			orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
				OrderedContainerRequests: containerRequests,
			})
		}

		if !cft.GetStepsConfig().GetHwTestConfig().GetSkipProvision() {
			containerRequests := []*skylab_test_runner.ContainerRequest{
				BuildProvisionContainerRequest(deviceId, IsAndroidProvisionState(dut.GetProvisionState())),
			}

			orderedTasks = append(orderedTasks, &skylab_test_runner.CrosTestRunnerRequest_Task{
				OrderedContainerRequests: containerRequests,
				Task: &skylab_test_runner.CrosTestRunnerRequest_Task_Provision{
					Provision: BuildProvisionRequest(deviceId, dut),
				},
			})
		}
	}

	if !cft.GetStepsConfig().GetHwTestConfig().GetSkipTestExecution() {
		containerRequests := []*skylab_test_runner.ContainerRequest{
			{
				DynamicIdentifier: CrosTest,
				Container: &api.Template{
					Container: &api.Template_CrosTest{
						CrosTest: &api.CrosTestTemplate{},
					},
				},
				ContainerImageKey: CrosTest,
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
							Value: CrosTest,
						},
						{
							Key:   "testRequest.testSuites",
							Value: "req.params.testSuites",
						},
						{
							Key:   "testRequest.primary",
							Value: PrimaryDevice,
						},
						{
							Key:   "testRequest.companions",
							Value: CompanionDevices,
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
					ContainerImageKey: CrosPublish,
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
								Path:     RdbPublishTestArtifactDir,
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
					ContainerImageKey: CrosPublish,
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
					ContainerImageKey: CrosPublish,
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

func BuildCrosDutRequest(deviceId string) *skylab_test_runner.ContainerRequest {
	return &skylab_test_runner.ContainerRequest{
		DynamicIdentifier: CrosDut + "-" + deviceId,
		Container: &api.Template{
			Container: &api.Template_CrosDut{
				CrosDut: &api.CrosDutTemplate{},
			},
		},
		ContainerImageKey: CrosDut,
		DynamicDeps: []*skylab_test_runner.DynamicDep{
			{
				Key:   "crosDut.cacheServer",
				Value: PrimaryDevice + ".dut.cacheServer.address",
			},
			{
				Key:   "crosDut.dutAddress",
				Value: deviceId + ".dutServer",
			},
		},
	}
}

func BuildProvisionRequest(deviceId string, device *skylab_test_runner.CFTTestRequest_Device) *skylab_test_runner.ProvisionRequest {
	var installRequest *api.InstallRequest
	var serviceAddress string
	if IsAndroidProvisionState(device.GetProvisionState()) {
		serviceAddress = AndroidProvision + "-" + deviceId
		installRequest = &api.InstallRequest{
			PreventReboot: false,
			Metadata:      device.GetProvisionState().GetProvisionMetadata(),
		}
	} else {
		serviceAddress = CrosProvision + "-" + deviceId
		crosProvisionMetadata, _ := anypb.New(&api.CrOSProvisionMetadata{})
		installRequest = &api.InstallRequest{
			ImagePath:     device.GetProvisionState().GetSystemImage().GetSystemImagePath(),
			PreventReboot: false,
			Metadata:      crosProvisionMetadata,
		}
	}
	return &skylab_test_runner.ProvisionRequest{
		ServiceAddress: &labapi.IpEndpoint{},
		InstallRequest: installRequest,
		DynamicDeps: []*skylab_test_runner.DynamicDep{
			{
				Key:   "serviceAddress",
				Value: serviceAddress,
			},
		},
		Target: deviceId,
	}
}

func BuildProvisionContainerRequest(deviceId string, isAndroid bool) *skylab_test_runner.ContainerRequest {
	var container *api.Template
	var imageKey string
	var key string
	if isAndroid {
		key = "androidProvision"
		imageKey = AndroidProvision
		container = &api.Template{
			Container: &api.Template_Generic{
				Generic: &api.GenericTemplate{
					BinaryName: "android-provision",
					BinaryArgs: []string{
						"server",
						"-port", "0",
					},
					DockerArtifactDir: "/tmp/provision",
					AdditionalVolumes: []string{
						"/creds:/creds",
					},
				},
			},
		}
	} else {
		key = "crosProvision"
		imageKey = CrosProvision
		container = &api.Template{
			Container: &api.Template_CrosProvision{
				CrosProvision: &api.CrosProvisionTemplate{
					InputRequest: &api.CrosProvisionRequest{},
				},
			},
		}
	}
	return &skylab_test_runner.ContainerRequest{
		DynamicIdentifier: imageKey + "-" + deviceId,
		Container:         container,
		ContainerImageKey: imageKey,
		DynamicDeps: []*skylab_test_runner.DynamicDep{
			{
				Key:   key + ".inputRequest.dut",
				Value: deviceId + ".dut",
			},
			{
				Key:   key + ".inputRequest.dutServer",
				Value: CrosDut + "-" + deviceId,
			},
		},
	}
}

func IsAndroidProvisionState(state *api.ProvisionState) bool {
	androidMetadata := &api.AndroidProvisionRequestMetadata{}
	err := state.GetProvisionMetadata().UnmarshalTo(androidMetadata)
	if err != nil {
		return false
	}
	return true
}
