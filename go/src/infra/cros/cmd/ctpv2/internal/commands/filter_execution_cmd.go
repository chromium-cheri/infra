// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/ctpv2/data"
	ctpv2_data "infra/cros/cmd/ctpv2/data"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/proto"
)

// FilterExecutionCmd represents test execution cmd.
type FilterExecutionCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	InputTestPlan *testapi.InternalTestplan
	ContainerInfo *ctpv2_data.ContainerInfo

	// Updates
	OutputTestPlan *testapi.InternalTestplan
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *FilterExecutionCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.extractDepsFromFilterStateKeeper(ctx, sk)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *FilterExecutionCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.updateFilterStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *FilterExecutionCmd) extractDepsFromFilterStateKeeper(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if sk.ContainerInfoQueue.Len() < 1 {
		return fmt.Errorf("cmd %q missing dependency: ContainerInfo", cmd.GetCommandType())
	}

	cmd.ContainerInfo = sk.ContainerInfoQueue.Remove(sk.ContainerInfoQueue.Front()).(*ctpv2_data.ContainerInfo)
	if cmd.ContainerInfo.ServiceEndpoint == nil {
		return fmt.Errorf("cmd %q missing dependency: ServiceEndpoint", cmd.GetCommandType())
	}

	if sk.TestPlanStates == nil || len(sk.TestPlanStates) == 0 {
		if sk.InitialInternalTestPlan != nil {
			// Set the first state from initial test plan
			sk.TestPlanStates = append(sk.TestPlanStates, sk.InitialInternalTestPlan)
			// Set the cmd input test plan
			cmd.InputTestPlan = proto.Clone(sk.InitialInternalTestPlan).(*testapi.InternalTestplan)
		} else {
			return fmt.Errorf("Cmd %q missing dependency: InputTestPlan", cmd.GetCommandType())
		}
	} else {
		// Get the last test plan state and set it as input test plan for current filter
		cmd.InputTestPlan = proto.Clone(sk.TestPlanStates[len(sk.TestPlanStates)-1]).(*testapi.InternalTestplan)
	}

	// if cmd.ContainerInfo.GetKey() == "ttcp-demo" {
	// 	cmd.InputTestPlan = addNTests(100)
	// }

	if cmd.ContainerInfo.GetKey() == "ttcp-demo" {
		cmd.InputTestPlan = &testapi.InternalTestplan{
			TestCases: []*testapi.CTPTestCase{
				&testapi.CTPTestCase{
					Name: "test0",
					Metadata: &testapi.TestCaseMetadata{
						TestCase: &testapi.TestCase{
							Id: &testapi.TestCase_Id{
								Value: "tast.test0",
							},
							Name: "test0",
						},
						TestCaseExec: &testapi.TestCaseExec{
							TestHarness: &testapi.TestHarness{
								TestHarnessType: &testapi.TestHarness_Tast_{},
							},
						},
						TestCaseInfo: &testapi.TestCaseInfo{
							VariantCategory: &testapi.DDDVariantCategory{
								Value: "{\"name\": \"WifiTeam:WiFi_MatFunc\"}",
							},
						},
					},
				},
				&testapi.CTPTestCase{
					Name: "test1",
					Metadata: &testapi.TestCaseMetadata{
						TestCase: &testapi.TestCase{
							Id: &testapi.TestCase_Id{
								Value: "tast.test1",
							},
							Name: "test1",
						},
						TestCaseExec: &testapi.TestCaseExec{
							TestHarness: &testapi.TestHarness{
								TestHarnessType: &testapi.TestHarness_Tast_{},
							},
						},
						TestCaseInfo: &testapi.TestCaseInfo{
							VariantCategory: &testapi.DDDVariantCategory{
								Value: "{\"name\": \"Common:context_agnostic\"}",
							},
						},
					},
				},
				&testapi.CTPTestCase{
					Name: "test2",
					Metadata: &testapi.TestCaseMetadata{
						TestCase: &testapi.TestCase{
							Id: &testapi.TestCase_Id{
								Value: "tast.test2",
							},
							Name: "test2",
						},
						TestCaseExec: &testapi.TestCaseExec{
							TestHarness: &testapi.TestHarness{
								TestHarnessType: &testapi.TestHarness_Tast_{},
							},
						},
						TestCaseInfo: &testapi.TestCaseInfo{
							VariantCategory: &testapi.DDDVariantCategory{
								Value: "{\"name\": \"HWID:touchpad_field_vendor_id:distinct_values\"}",
							},
						},
					},
				},
			},
			SuiteInfo: &testapi.SuiteInfo{
				SuiteMetadata: &testapi.SuiteMetadata{
					Channels: []string{
						"tot",
					},
					Pool: "DUT_POOL_QUOTA",
				},
				SuiteRequest: &testapi.SuiteRequest{
					SuiteRequest: &testapi.SuiteRequest_TestSuite{
						TestSuite: &testapi.TestSuite{
							Name: "xyz_suite",
							Spec: &testapi.TestSuite_TestCaseTagCriteria_{
								TestCaseTagCriteria: &testapi.TestSuite_TestCaseTagCriteria{
									Tags: []string{
										"group:mainline",
									},
									TagExcludes: []string{
										"informational",
									},
									TestNames: []string{
										"example",
									},
								},
							},
						},
					},
				},
			},
		}
	}

	return nil
}

func addNTests(n int) *testapi.InternalTestplan {
	testCases := []*testapi.CTPTestCase{}

	for i := 0; i < n; i++ {
		testCase := &testapi.CTPTestCase{
			Name: fmt.Sprintf("test%d", i),
			Metadata: &testapi.TestCaseMetadata{
				TestCase: &testapi.TestCase{
					Id: &testapi.TestCase_Id{
						Value: fmt.Sprintf("tast.test%d", i),
					},
					Name: fmt.Sprintf("test%d", i),
				},
				TestCaseExec: &testapi.TestCaseExec{
					TestHarness: &testapi.TestHarness{
						TestHarnessType: &testapi.TestHarness_Tast_{},
					},
				},
				TestCaseInfo: &testapi.TestCaseInfo{
					VariantCategory: &testapi.DDDVariantCategory{
						Value: "{\"name\": \"HWID:touchpad_field_vendor_id:distinct_values\"}",
					},
				},
			},
		}

		testCases = append(testCases, testCase)
	}

	return &testapi.InternalTestplan{
		TestCases: testCases,
		SuiteInfo: &testapi.SuiteInfo{
			SuiteMetadata: &testapi.SuiteMetadata{
				Channels: []string{
					"tot",
				},
				Pool: "DUT_POOL_QUOTA",
			},
			SuiteRequest: &testapi.SuiteRequest{
				SuiteRequest: &testapi.SuiteRequest_TestSuite{
					TestSuite: &testapi.TestSuite{
						Name: "xyz_suite",
						Spec: &testapi.TestSuite_TestCaseTagCriteria_{
							TestCaseTagCriteria: &testapi.TestSuite_TestCaseTagCriteria{
								Tags: []string{
									"group:mainline",
								},
								TagExcludes: []string{
									"informational",
								},
								TestNames: []string{
									"example",
								},
							},
						},
					},
				},
			},
		},
	}
}

func (cmd *FilterExecutionCmd) updateFilterStateKeeper(ctx context.Context, sk *data.FilterStateKeeper) error {
	if err := common.ValidateTestPlans(cmd.InputTestPlan, cmd.OutputTestPlan); err != nil {
		return fmt.Errorf("Cmd %q failed with test plan validation: %s", cmd.GetCommandType(), err)
	}

	// Add the validated output testplan to test plan states.
	sk.TestPlanStates = append(sk.TestPlanStates, cmd.OutputTestPlan)

	return nil
}

func NewFilterExecutionCmd(executor interfaces.ExecutorInterface) *FilterExecutionCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(FilterExecutionCmdType, executor)
	cmd := &FilterExecutionCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
