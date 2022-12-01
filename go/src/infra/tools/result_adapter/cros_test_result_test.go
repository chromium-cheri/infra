// Copyright 2022 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"strings"
	"testing"

	"github.com/golang/protobuf/ptypes/duration"
	. "github.com/smartystreets/goconvey/convey"
	configpb "go.chromium.org/chromiumos/config/go"
	apipb "go.chromium.org/chromiumos/config/go/test/api"
	artifactpb "go.chromium.org/chromiumos/config/go/test/artifact"
	labpb "go.chromium.org/chromiumos/config/go/test/lab/api"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/resultdb/pbutil"
	pb "go.chromium.org/luci/resultdb/proto/v1"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCrosTestResultConversions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	testResultsJson := `
	{
		"version":1,
		"test_invocation": {
			"primary_execution_info":{
				"build_info":{
					"name":"hatch-cq/R106-15048.0.0",
					"milestone":106,
					"chrome_os_version":"15048.0.0",
					"source":"hatch-cq",
					"board":"hatch"
				},
				"dut_info":{
					"dut":{
						"chromeos":{
							"name":"chromeos15-row4-rack5-host1",
							"dut_model":{
								"model_name":"nipperkin"
							}
						}
					}
				}
			}
		},
		"test_runs":[
			{
				"test_case_info":{
					"test_case_metadata":{
						"test_case":{
							"id":{
								"value":"invocations/build-8803850119519478545/tests/rlz_CheckPing/results/567764de-00001"
							},
							"name":"rlz_CheckPing"
						}
					},
					"test_case_result":{
						"pass":{},
						"start_time":"2022-09-07T18:53:33.983328614Z",
						"duration": "60s"
					}
				},
				"logs_info":[
					{
						"host_type":"GS",
						"path":"gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"
					}
				]
			},
			{
				"test_case_info":{
					"test_case_metadata":{
						"test_case":{
							"id":{
								"value":"invocations/build-8803850119519478545/tests/power_Resume/results/567764de-00002"
							},
							"name":"power_Resume"
						}
					},
					"test_case_result":{
						"fail":{},
						"reason": "Test failed",
						"start_time":"2022-09-07T18:53:34.983328614Z",
						"duration": "120.1s"
					}
				},
				"logs_info":[
					{
						"host_type":"GS",
						"path":"gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da04"
					}
				]
			}
		]
	}
	`

	testResult := &artifactpb.TestResult{
		Version: 1,
		TestInvocation: &artifactpb.TestInvocation{
			PrimaryExecutionInfo: &artifactpb.ExecutionInfo{
				BuildInfo: &artifactpb.BuildInfo{
					Name:            "hatch-cq/R106-15048.0.0",
					Milestone:       106,
					ChromeOsVersion: "15048.0.0",
					Source:          "hatch-cq",
					Board:           "hatch",
				},
				DutInfo: &artifactpb.DutInfo{
					Dut: &labpb.Dut{
						DutType: &labpb.Dut_Chromeos{
							Chromeos: &labpb.Dut_ChromeOS{
								Name: "chromeos15-row4-rack5-host1",
								DutModel: &labpb.DutModel{
									ModelName: "nipperkin",
								},
							},
						},
					},
				},
			},
		},
		TestRuns: []*artifactpb.TestRun{
			{
				TestCaseInfo: &artifactpb.TestCaseInfo{
					TestCaseMetadata: &apipb.TestCaseMetadata{
						TestCase: &apipb.TestCase{
							Id: &apipb.TestCase_Id{
								Value: "invocations/build-8803850119519478545/tests/rlz_CheckPing/results/567764de-00001",
							},
							Name: "rlz_CheckPing",
						},
					},
					TestCaseResult: &apipb.TestCaseResult{
						Verdict:   &apipb.TestCaseResult_Pass_{},
						StartTime: timestamppb.New(parseTime("2022-09-07T18:53:33.983328614Z")),
						Duration:  &duration.Duration{Seconds: 60},
					},
				},
				LogsInfo: []*configpb.StoragePath{
					{
						HostType: configpb.StoragePath_GS,
						Path:     "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03",
					},
				},
			},
			{
				TestCaseInfo: &artifactpb.TestCaseInfo{
					TestCaseMetadata: &apipb.TestCaseMetadata{
						TestCase: &apipb.TestCase{
							Id: &apipb.TestCase_Id{
								Value: "invocations/build-8803850119519478545/tests/power_Resume/results/567764de-00002",
							},
							Name: "power_Resume",
						},
					},
					TestCaseResult: &apipb.TestCaseResult{
						Verdict:   &apipb.TestCaseResult_Fail_{},
						Reason:    "Test failed",
						StartTime: timestamppb.New(parseTime("2022-09-07T18:53:34.983328614Z")),
						Duration:  &duration.Duration{Seconds: 120, Nanos: 100000000},
					},
				},
				LogsInfo: []*configpb.StoragePath{
					{
						HostType: configpb.StoragePath_GS,
						Path:     "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da04",
					},
				},
			},
		},
	}

	Convey(`From JSON works`, t, func() {
		results := &CrosTestResult{}
		err := results.ConvertFromJSON(strings.NewReader(testResultsJson))
		So(err, ShouldBeNil)
		So(results.TestResult, ShouldResembleProto, testResult)
	})

	Convey(`ToProtos works`, t, func() {
		Convey("Basic", func() {
			results := &CrosTestResult{}
			results.ConvertFromJSON(strings.NewReader(testResultsJson))
			testResults, err := results.ToProtos(ctx)
			So(err, ShouldBeNil)

			expected := []*sinkpb.TestResult{
				{
					TestId:    "rlz_CheckPing",
					Expected:  true,
					Status:    pb.TestStatus_PASS,
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:33.983328614Z")),
					Duration:  &duration.Duration{Seconds: 60},
					Tags: SortTags([]*pb.StringPair{
						pbutil.StringPair("board", "hatch"),
						pbutil.StringPair("build", "R106-15048.0.0"),
						pbutil.StringPair("hostname", "chromeos15-row4-rack5-host1"),
						pbutil.StringPair("image", "hatch-cq/R106-15048.0.0"),
						pbutil.StringPair("logs_url", "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"),
						pbutil.StringPair("model", "nipperkin"),
						pbutil.StringPair("multiduts", "False"),
					}),
				},
				{
					TestId:   "power_Resume",
					Expected: false,
					Status:   pb.TestStatus_FAIL,
					FailureReason: &pb.FailureReason{
						PrimaryErrorMessage: "Test failed",
					},
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:34.983328614Z")),
					Duration:  &duration.Duration{Seconds: 120, Nanos: 100000000},
					Tags: SortTags([]*pb.StringPair{
						pbutil.StringPair("board", "hatch"),
						pbutil.StringPair("build", "R106-15048.0.0"),
						pbutil.StringPair("hostname", "chromeos15-row4-rack5-host1"),
						pbutil.StringPair("image", "hatch-cq/R106-15048.0.0"),
						pbutil.StringPair("logs_url", "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da04"),
						pbutil.StringPair("model", "nipperkin"),
						pbutil.StringPair("multiduts", "False"),
					}),
				},
			}
			So(testResults, ShouldHaveLength, 2)
			So(testResults, ShouldResembleProto, expected)
		})

		Convey(`Check expected skip and unexpected skip tests`, func() {
			testResultsJson := `
			{
				"test_runs":[
					{
						"test_case_info":{
							"test_case_metadata":{
								"test_case":{
									"id":{
										"value":"invocations/build-8803850119519478545/tests/rlz_CheckPing/results/567764de-00001"
									},
									"name":"rlz_CheckPing"
								}
							},
							"test_case_result":{
								"skip":{},
								"reason": "Test was skipped expectedly",
								"start_time":"2022-09-07T18:53:33.983328614Z",
								"duration": "60s"
							}
						}
					},
					{
						"test_case_info":{
							"test_case_metadata":{
								"test_case":{
									"id":{
										"value":"invocations/build-8803850119519478545/tests/power_Resume/results/567764de-00002"
									},
									"name":"power_Resume"
								}
							},
							"test_case_result":{
								"not_run":{},
								"reason": "Test has not run yet",
								"start_time":"2022-09-07T18:53:34.983328614Z",
								"duration": "120.1s"
							}
						}
					}
				]
			}
			`
			results := &CrosTestResult{}
			results.ConvertFromJSON(strings.NewReader(testResultsJson))
			testResults, err := results.ToProtos(ctx)
			So(err, ShouldBeNil)

			expected := []*sinkpb.TestResult{
				{
					TestId:   "rlz_CheckPing",
					Expected: true,
					Status:   pb.TestStatus_SKIP,
					FailureReason: &pb.FailureReason{
						PrimaryErrorMessage: "Test was skipped expectedly",
					},
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:33.983328614Z")),
					Duration:  &duration.Duration{Seconds: 60},
				},
				{
					TestId:   "power_Resume",
					Expected: false,
					Status:   pb.TestStatus_SKIP,
					FailureReason: &pb.FailureReason{
						PrimaryErrorMessage: "Test has not run yet",
					},
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:34.983328614Z")),
					Duration:  &duration.Duration{Seconds: 120, Nanos: 100000000},
				},
			}
			So(testResults, ShouldHaveLength, 2)
			So(testResults, ShouldResembleProto, expected)
		})

		Convey(`Check the full list of tags`, func() {
			testResultsJson := `
			{
				"test_invocation": {
					"primary_execution_info":{
						"build_info":{
							"name":"hatch-cq/R106-15048.0.0",
							"milestone":106,
							"chrome_os_version":"15048.0.0",
							"source":"hatch-cq",
							"board":"hatch",
							"build_metadata":{
								"firmware":{
									"ro_version":"Google_Voema.13672.224.0",
									"rw_version":"Google_Voema.13672.224.0"
								},
								"kernel":{
									"version":"5.4.151-16902-g93699f4e73de"
								},
								"sku":{
									"hwid_sku":"katsu_MT8183_0B"
								},
								"chipset":{
									"wifi_chip":"marvell"
								},
								"cellular":{
									"carrier":"CARRIER_ESIM"
								},
								"lacros":{
									"ash_version":"109.0.5391.0",
									"lacros_version":"109.0.5391.0"
								}
							}
						},
						"dut_info":{
							"dut":{
								"chromeos":{
									"name":"chromeos15-row4-rack5-host1",
									"dut_model":{
										"model_name":"nipperkin"
									}
								}
							}
						},
						"skylab_info":{
							"drone_info":{
								"drone":"skylab-drone-deployment-prod-6dc79d4f9-czjlj",
								"drone_server":"chromeos4-row4-rack1-drone8"
							},
							"swarming_info":{
								"task_id":"59f0e13fe7af0710",
								"suite_task_id":"59ef5e9532bbd611",
								"task_name":"bb-8818737803155059937-chromeos/general/Full",
								"pool":"ChromeOSSkylab",
								"label_pool":"DUT_POOL_QUOTA"
							},
							"buildbucket_info":{
								"id":8818737803155059937,
								"ancestor_ids":[
									8814950840874708945,
									8814951792758733697
								]
							}
						}
					}
				},
				"test_runs":[
					{
						"test_case_info":{
							"test_case_metadata":{
								"test_case":{
									"id":{
										"value":"invocations/build-8803850119519478545/tests/rlz_CheckPing/results/567764de-00001"
									},
									"name":"rlz_CheckPing"
								}
							},
							"test_case_result":{
								"pass":{},
								"start_time":"2022-09-07T18:53:33.983328614Z",
								"duration": "60s"
							},
							"display_name":"hatch-cq/R102-14632.0.0-62834-8818718496810023809/wificell-cq/tast.wificell-cq",
							"branch":"main",
							"main_builder_name":"main-release",
							"contacts": ["user@google.com"]
						},
						"logs_info":[
							{
								"host_type":"GS",
								"path":"gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"
							}
						],
						"time_info":{
							"queued_time":"2022-06-03T18:53:33.983328614Z"
						}
					}
				]
			}
			`
			results := &CrosTestResult{}
			results.ConvertFromJSON(strings.NewReader(testResultsJson))
			testResults, err := results.ToProtos(ctx)
			So(err, ShouldBeNil)

			expected := []*sinkpb.TestResult{
				{
					TestId:    "rlz_CheckPing",
					Expected:  true,
					Status:    pb.TestStatus_PASS,
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:33.983328614Z")),
					Duration:  &duration.Duration{Seconds: 60},
					Tags: SortTags([]*pb.StringPair{
						pbutil.StringPair("ancestor_buildbucket_ids", "8814950840874708945,8814951792758733697"),
						pbutil.StringPair("board", "hatch"),
						pbutil.StringPair("branch", "main"),
						pbutil.StringPair("build", "R106-15048.0.0"),
						pbutil.StringPair("contacts", "user@google.com"),
						pbutil.StringPair("declared_name", "hatch-cq/R102-14632.0.0-62834-8818718496810023809/wificell-cq/tast.wificell-cq"),
						pbutil.StringPair("drone", "skylab-drone-deployment-prod-6dc79d4f9-czjlj"),
						pbutil.StringPair("drone_server", "chromeos4-row4-rack1-drone8"),
						pbutil.StringPair("hostname", "chromeos15-row4-rack5-host1"),
						pbutil.StringPair("image", "hatch-cq/R106-15048.0.0"),
						pbutil.StringPair("job_name", "bb-8818737803155059937-chromeos/general/Full"),
						pbutil.StringPair("logs_url", "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"),
						pbutil.StringPair("main_builder_name", "main-release"),
						pbutil.StringPair("model", "nipperkin"),
						pbutil.StringPair("multiduts", "False"),
						pbutil.StringPair("pool", "ChromeOSSkylab"),
						pbutil.StringPair("queued_time", "2022-06-03 18:53:33.983328614 +0000 UTC"),
						pbutil.StringPair("ro_fwid", "Google_Voema.13672.224.0"),
						pbutil.StringPair("rw_fwid", "Google_Voema.13672.224.0"),
						pbutil.StringPair("suite_task_id", "59ef5e9532bbd611"),
						pbutil.StringPair("task_id", "59f0e13fe7af0710"),
						pbutil.StringPair("label_pool", "DUT_POOL_QUOTA"),
						pbutil.StringPair("wifi_chip", "marvell"),
						pbutil.StringPair("kernel_version", "5.4.151-16902-g93699f4e73de"),
						pbutil.StringPair("hwid_sku", "katsu_MT8183_0B"),
						pbutil.StringPair("carrier", "CARRIER_ESIM"),
						pbutil.StringPair("ash_version", "109.0.5391.0"),
						pbutil.StringPair("lacros_version", "109.0.5391.0"),
					}),
				},
			}
			So(testResults, ShouldHaveLength, 1)
			So(testResults, ShouldResembleProto, expected)
		})

		Convey(`Check multi DUT testing`, func() {
			testResultsJson := `
			{
				"test_invocation": {
					"primary_execution_info":{
						"build_info":{
							"name":"hatch-cq/R106-15048.0.0",
							"milestone":106,
							"chrome_os_version":"15048.0.0",
							"source":"hatch-cq",
							"board":"hatch"
						},
						"dut_info":{
							"dut":{
								"chromeos":{
									"name":"chromeos15-row4-rack5-host1",
									"dut_model":{
										"model_name":"nipperkin"
									}
								}
							}
						}
					},
					"secondary_executions_info": [
						{
							"build_info":{
								"name":"brya-cq/R106-15048.0.0",
								"milestone":106,
								"chrome_os_version":"15048.0.0",
								"source":"brya-cq",
								"board":"brya"
							},
							"dut_info":{
								"dut":{
									"chromeos":{
										"name":"chromeos15-row4-rack5-host1",
										"dut_model":{
											"model_name":"gimble"
										}
									}
								}
							}
						}
					]
				},
				"test_runs":[
					{
						"test_case_info":{
							"test_case_metadata":{
								"test_case":{
									"id":{
										"value":"invocations/build-8803850119519478545/tests/rlz_CheckPing/results/567764de-00001"
									},
									"name":"rlz_CheckPing"
								}
							},
							"test_case_result":{
								"pass":{},
								"start_time":"2022-09-07T18:53:33.983328614Z",
								"duration": "60s"
							}
						},
						"logs_info":[
							{
								"host_type":"GS",
								"path":"gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"
							}
						]
					}
				]
			}
			`
			results := &CrosTestResult{}
			results.ConvertFromJSON(strings.NewReader(testResultsJson))
			testResults, err := results.ToProtos(ctx)
			So(err, ShouldBeNil)

			expected := []*sinkpb.TestResult{
				{
					TestId:    "rlz_CheckPing",
					Expected:  true,
					Status:    pb.TestStatus_PASS,
					StartTime: timestamppb.New(parseTime("2022-09-07T18:53:33.983328614Z")),
					Duration:  &duration.Duration{Seconds: 60},
					Tags: SortTags([]*pb.StringPair{
						pbutil.StringPair("board", "hatch"),
						pbutil.StringPair("build", "R106-15048.0.0"),
						pbutil.StringPair("hostname", "chromeos15-row4-rack5-host1"),
						pbutil.StringPair("image", "hatch-cq/R106-15048.0.0"),
						pbutil.StringPair("logs_url", "gs://chromeos-test-logs/test-runner/prod/2022-09-07/98098abe-da4f-4bfa-bef5-9cbc4936da03"),
						pbutil.StringPair("model", "nipperkin"),
						pbutil.StringPair("multiduts", "True"),
						pbutil.StringPair("primary_board", "hatch"),
						pbutil.StringPair("primary_model", "nipperkin"),
						pbutil.StringPair("secondary_boards", "brya"),
						pbutil.StringPair("secondary_models", "gimble"),
					}),
				},
			}
			So(testResults, ShouldHaveLength, 1)
			So(testResults, ShouldResembleProto, expected)
		})
	})
}
