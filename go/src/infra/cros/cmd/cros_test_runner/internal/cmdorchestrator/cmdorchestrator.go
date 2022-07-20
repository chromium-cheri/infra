package cmdorchestrator

import (
	"context"
	"os"
	"path/filepath"

	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/runner"

	"github.com/golang/protobuf/proto"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/luciexe/build"
)

type CmdOrchestrator interface {
	LoadDutTopology(ctx context.Context) error
	FindTests(ctx context.Context) error
	Provision(ctx context.Context) error
	ExecuteTests(ctx context.Context) error
	PublishResults(ctx context.Context) error
}

type CftCmdOrchestrator struct {
	CrosToolRunner        runner.CrosToolRunner
	CftTestRequest        *skylab_test_runner.CFTTestRequest
	DutTopology           *lab_api.DutTopology
	TestFinderResponse    *test_api.CrosTestFinderResponse
	CrosDutResponse       *proto.Message
	ProvisionResponse     *proto.Message
	TestExecutionResponse *proto.Message
	ResultPublishResponse *proto.Message
}

func (cftCmdOrch *CftCmdOrchestrator) LoadDutTopology(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "InventoryService: Load dut topology")
	var err error
	defer func() { step.End(err) }()
	// Load Dut Topology
	mockLogs(ctx, step)
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) Provision(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Provision")
	var err error
	defer func() { step.End(err) }()
	// Provision
	mockLogs(ctx, step)
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) ExecuteTests(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Tests execution")
	var err error
	defer func() { step.End(err) }()
	// Execute tests
	mockLogs(ctx, step)
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) PublishResults(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Publish results")
	var err error
	defer func() { step.End(err) }()
	// Execute tests
	mockLogs(ctx, step)
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) FindTests(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Find tests")
	var err error
	defer func() { step.End(err) }()

	execPath, err := os.Executable()
	path := filepath.Dir(execPath)

	// Will construct the request from CFTTestRequest
	// Mocking for led testing now
	/*
		testFinderInput := test_api.CrosToolRunnerTestFinderRequest{
			TestSuites: []*test_api.TestSuite{
				{
					Name: "bvt-tast-cq",
					Spec: &test_api.TestSuite_TestCaseTagCriteria_{
						TestCaseTagCriteria: &test_api.TestSuite_TestCaseTagCriteria{
							Tags:        []string{"group:mainline"},
							TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
						},
					},
				},
			},
			ArtifactDir:          path,
			ContainerMetadataKey: "kevin",
		}
	*/
	testFinderInput := test_api.CrosToolRunnerTestFinderRequest{
		TestSuites: []*test_api.TestSuite{
			{
				Name: "foo",
				Spec: &test_api.TestSuite_TestCaseTagCriteria_{
					TestCaseTagCriteria: &test_api.TestSuite_TestCaseTagCriteria{
						Tags: []string{"suite:py3-beta"},
					},
				},
			},
		},
		ArtifactDir:          path,
		ContainerMetadataKey: "kevin",
	}

	cftCmdOrch.TestFinderResponse, err = cftCmdOrch.CrosToolRunner.FindTests(ctx, &testFinderInput)
	return err
}

// mockLogs is used to mock logs in each command for led testing
func mockLogs(ctx context.Context, step *build.Step) {
	testFinderInput := test_api.CrosToolRunnerTestFinderRequest{
		TestSuites: []*test_api.TestSuite{
			{
				Name: "bvt-tast-cq",
				Spec: &test_api.TestSuite_TestCaseTagCriteria_{
					TestCaseTagCriteria: &test_api.TestSuite_TestCaseTagCriteria{
						Tags:        []string{"group:mainline"},
						TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
					},
				},
			},
		},
		ArtifactDir:          "mocked-path",
		ContainerMetadataKey: "kevin",
	}

	mockCmd := "sudo ctr -input foo/bar -output foo/bar -f true"
	common.LogProto(ctx, step, &testFinderInput, "request")
	common.LogExecutionDetails(ctx, step, mockCmd)
	common.LogProto(ctx, step, &testFinderInput, "response")
}
