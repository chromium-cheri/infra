package cmdorchestrator

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"

	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/cmds"
	"infra/cros/cmd/cros_test_runner/internal/runner"

	"github.com/google/uuid"
	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/config/go/longrunning"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	test_api_metadata "go.chromium.org/chromiumos/config/go/test/api/metadata"
	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

// type CmdOrchestrator interface {
// 	LoadDutTopology(ctx context.Context) error
// 	FindTests(ctx context.Context) error
// 	Provision(ctx context.Context) error
// 	ExecuteTests(ctx context.Context) error
// 	PublishResults(ctx context.Context) error
// }

type CftCmdOrchestrator struct {
	CrosToolRunner         runner.CrosToolRunner
	ContainerMetadata      api.ContainerMetadata
	ContainerMetadataKey   string
	ContainerImageMap      api.ContainerImageMap
	CrosDutContainer       *cmds.CrosDutContainer
	CrosProvisionContainer *cmds.CrosProvisionContainer
	CrosTestContainer      *cmds.CrosTestContainer
	CftTestRequest         *skylab_test_runner.CFTTestRequest
	DutTopology            *lab_api.DutTopology
	TestFinderResponse     *test_api.CrosTestFinderResponse
	CrosDutResponse        *proto.Message
	ProvisionResponse      *proto.Message
	TestExecutionResponse  *test_api.CrosTestResponse
	ResultPublishResponse  *proto.Message
}

const GsRoot = "gs://chromeos-test-logs/test-runner/prod"

func (cftCmdOrch *CftCmdOrchestrator) LoadDutTopology(ctx context.Context, hostName string) (*lab_api.DutTopology, error) {
	step, ctx := build.StartStep(ctx, "InventoryService: Load dut topology")
	var err error
	defer func() { step.End(err) }()
	// Load Dut Topology
	labDutTopo, err := cmds.GetDUTTopology(ctx, hostName)
	if err != nil {
		// Output error to stdout during testing
		fmt.Println("Error getting DUT topology: ", err.Error())
		return nil, errors.Annotate(err, "get dut topology").Err()
	}
	common.WriteProtoToStepLog(ctx, step, labDutTopo, "Dut Topology")
	logging.Infof(ctx, "luciexe: %s", os.Getenv("LUCI_CONTEXT"))
	// extra logging
	filePath := os.Getenv("LUCI_CONTEXT")
	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		logging.Infof(ctx, "%s reading file '%s' at '%s' failed:%s", "msgToAdd", "fileName", filePath, err)
		return nil, err
	}
	writer := step.Log("luci_context")
	_, err = writer.Write(fileContents)
	if err != nil {
		logging.Infof(ctx, "%s writing contains '%s' at '%s' failed:%s", "msgToAdd", "fileName", "rootDir", err)
	}
	logging.Infof(ctx, "%s file '%s' info at '%s':\n\n%s\n", "msgToAdd", "fileName", filePath, string(fileContents))
	return labDutTopo, nil
}

func (cftCmdOrch *CftCmdOrchestrator) GcloudLogin(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Gcloud Auth")
	var err error
	defer func() { step.End(err) }()
	// Load Dut Topology
	resp, err := cftCmdOrch.CrosToolRunner.GcloudAuth(ctx)
	if err != nil {
		// Output error to stdout during testing
		fmt.Println("Error during gcloud auth: ", err.Error())
		return errors.Annotate(err, "Gcloud Auth").Err()
	}
	common.WriteProtoToStepLog(ctx, step, resp, "Response")
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) StartDutConnection(ctx context.Context, dutTopology *lab_api.DutTopology) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Start Cros-dut")
	var err error
	defer func() { step.End(err) }()
	// Start dut container
	dutImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-dut"]
	if !ok {
		return fmt.Errorf("Could not find cros-dut container info")
	}
	dutImagePath, err := common.CreateImagePath(ctx, dutImageInfo)
	if err != nil {
		return errors.Annotate(err, "Dut connection err").Err()
	}
	primaryDut := dutTopology.Duts[0]
	dutTemplate := &test_api.CrosDutTemplate{CacheServer: primaryDut.GetCacheServer().GetAddress(), DutAddress: primaryDut.GetChromeos().GetSsh()}
	dutContainer := &cmds.CrosDutContainer{ContainerImage: dutImagePath, CrosDutTemplate: dutTemplate}
	cftCmdOrch.CrosDutContainer = dutContainer

	err = cmds.StartDutContainer(ctx, cftCmdOrch.CrosToolRunner, dutContainer)
	if err != nil {
		return errors.Annotate(err, "Dut connection err").Err()
	}

	// Get dut container
	getDutContainerReq := test_api.GetContainerRequest{Name: dutContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getDutContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get dut container err: ").Err()
	}

	dutLog := step.Log("Cros-Dut Log---1")
	common.AddFileContentsToLog(ctx, "log.txt", dutContainer.TempDirLoc, "Reading cros-dut log file.", dutLog)

	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) Provision(ctx context.Context, dutTopology *lab_api.DutTopology) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Provision")
	var err error
	defer func() { step.End(err) }()

	// Start provision container
	containerImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-provision"]
	if !ok {
		return fmt.Errorf("Could not find cros-provision container info")
	}
	provisionImagePath, err := common.CreateImagePath(ctx, containerImageInfo)
	if err != nil {
		return errors.Annotate(err, "Provision err").Err()
	}

	// Mocking dut server address (Need to get it from CTR)
	//dutServerAddress := &lab_api.IpEndpoint{Address: fmt.Sprintf("%s://%s", "ctr-container-port", dutContainer.Name), Port: 0}
	//dutServerAddress := &lab_api.IpEndpoint{Address: fmt.Sprintf("%s://%s", "ctr-host-ip", dutContainer.Name), Port: 0}
	dutServerAddress := &lab_api.IpEndpoint{Address: "localhost", Port: 43144}

	logging.Infof(ctx, "dutServerAddress: %s", dutServerAddress)

	provisionInputReq := &test_api.CrosProvisionRequest{Dut: dutTopology.Duts[0], ProvisionState: cftCmdOrch.CftTestRequest.GetPrimaryDut().GetProvisionState(), DutServer: dutServerAddress}
	provisionTemplate := &test_api.CrosProvisionTemplate{InputRequest: provisionInputReq}
	provisionContainer := &cmds.CrosProvisionContainer{ContainerImage: provisionImagePath, CrosProvisionTemplate: provisionTemplate}
	cftCmdOrch.CrosProvisionContainer = provisionContainer

	err = cmds.StartProvisionContainer(ctx, cftCmdOrch.CrosToolRunner, provisionContainer)
	if err != nil {
		return errors.Annotate(err, "Provision err").Err()
	}

	// Get provision container
	getProvisionContainerReq := test_api.GetContainerRequest{Name: provisionContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getProvisionContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get provision container err: ").Err()
	}

	provisionLog := step.Log("Cros-Provision Log---1")
	common.AddFileContentsToLog(ctx, "log.txt", provisionContainer.TempDirLoc, "Reading cros-provision log file.", provisionLog)

	// Connect to provision server
	provisionServerAddress := "[::]:43145"
	provisionClient, err := cmds.ConnectToProvsionServer(ctx, provisionServerAddress)
	if err != nil {
		return errors.Annotate(err, "Connect to provision server err: ").Err()
	}

	// Provision
	metadata, err := anypb.New(&test_api.CrOSProvisionMetadata{})
	if err != nil {
		return errors.Annotate(err, "provision request err: ").Err()
	}
	req := &test_api.InstallRequest{ImagePath: cftCmdOrch.CftTestRequest.GetPrimaryDut().GetProvisionState().GetSystemImage().GetSystemImagePath(), PreventReboot: false, Metadata: metadata}
	common.WriteProtoToStepLog(ctx, step, req, "provision request")

	provisionOp, err := provisionClient.Install(ctx, req, grpc.EmptyCallOption{})
	if err != nil {
		// dutLog3 := step.Log("Cros-Dut Log---3")
		// common.AddFileContentsToLog(ctx, "log.txt", dutContainer.TempDirLoc, "Reading cros-dut log file.", dutLog3)

		provisionLog3 := step.Log("Cros-Provision Log---3")
		common.AddFileContentsToLog(ctx, "log.txt", provisionContainer.TempDirLoc, "Reading cros-provision log file.", provisionLog3)
		return errors.Annotate(err, "provision install grpc err: ").Err()
	}

	for !provisionOp.Done {
		logging.Infof(ctx, "<cros-provision>: !op.Done")
		time.Sleep(5 * time.Second)
	}

	provisionResp := &test_api.InstallResponse{}

	switch x := provisionOp.Result.(type) {
	case *longrunning.Operation_Error:
		logging.Infof(ctx, "<cros-provision>: LRO ERROR: %s", x.Error.Message)
		return fmt.Errorf(x.Error.Message)
	case *longrunning.Operation_Response:
		logging.Infof(ctx, "<cros-provision>: LRO RESPONSE: %s", x.Response)
		if err := x.Response.UnmarshalTo(provisionResp); err != nil {
			logging.Infof(ctx, "<cros-provision>: LRO RESPONSE unmarshalling error: %s", err.Error())
		}
	}

	// if (*provisionResp) == test_api.InstallResponse{}) {
	// 	logging.Infof(ctx, "<cros-provision>: LRO RESPONSE is empty")
	// }

	//provisionRespLog = step.Log("Provisoin Resp")
	common.WriteProtoToStepLog(ctx, step, provisionResp, "provision response")

	// dutLog2 := step.Log("Cros-Dut Log---2")
	// common.AddFileContentsToLog(ctx, "log.txt", dutContainer.TempDirLoc, "Reading cros-dut log file.", dutLog2)

	provisionLog2 := step.Log("Cros-Provision Log---2")
	common.AddFileContentsToLog(ctx, "log.txt", provisionContainer.TempDirLoc, "Reading cros-provision log file.", provisionLog2)

	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) ExecuteTests(ctx context.Context, dutTopology *lab_api.DutTopology) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Tests execution")
	var err error
	defer func() { step.End(err) }()
	// Start test container
	testImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-test"]
	if !ok {
		return fmt.Errorf("Could not find cros-test container info")
	}
	testImagePath, err := common.CreateImagePath(ctx, testImageInfo)
	if err != nil {
		return errors.Annotate(err, "Provision err").Err()
	}

	testContainer := &cmds.CrosTestContainer{ContainerImage: testImagePath, CrosTestTemplate: &test_api.CrosTestTemplate{}}

	err = cmds.StartTestContainer(ctx, cftCmdOrch.CrosToolRunner, testContainer)
	if err != nil {
		return errors.Annotate(err, "Start test container err").Err()
	}

	cftCmdOrch.CrosTestContainer = testContainer

	// Get test container
	getTestContainerReq := test_api.GetContainerRequest{Name: testContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getTestContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get test container err: ").Err()
	}

	// Connect to test server
	//testServerAddress := "[::]:43146"
	testServerAddress := "[::]:8001"
	testClient, err := cmds.ConnectToTestServer(ctx, testServerAddress)
	if err != nil {
		return errors.Annotate(err, "Connect to test server err: ").Err()
	}

	// test execution
	// TODO : consider adding libsserver
	dutServerAddress := &lab_api.IpEndpoint{Address: "localhost", Port: 43144}
	testReq := &test_api.CrosTestRequest{TestSuites: cftCmdOrch.CftTestRequest.GetTestSuites(), Primary: &test_api.CrosTestRequest_Device{Dut: dutTopology.GetDuts()[0], DutServer: dutServerAddress}, Companions: []*test_api.CrosTestRequest_Device{}}
	common.WriteProtoToStepLog(ctx, step, testReq, "test request")

	testExecOp, err := testClient.RunTests(ctx, testReq, grpc.EmptyCallOption{})
	if err != nil {
		testLog1 := step.Log("Cros-test Log1")
		common.AddFileContentsToLog(ctx, "log.txt", testContainer.TempDirLoc, "Reading cros-test log file.", testLog1)
		return errors.Annotate(err, "cros-test run-test grpc err: ").Err()
	}

	for !testExecOp.Done {
		logging.Infof(ctx, "<cros-test>: !op.Done")
		time.Sleep(5 * time.Second)
	}

	testResp := &test_api.CrosTestResponse{}

	switch x := testExecOp.Result.(type) {
	case *longrunning.Operation_Error:
		logging.Infof(ctx, "<cros-test>: LRO ERROR: %s", x.Error.Message)
		return fmt.Errorf(x.Error.Message)
	case *longrunning.Operation_Response:
		logging.Infof(ctx, "<cros-test>: LRO RESPONSE: %s", x.Response)
		if err := x.Response.UnmarshalTo(testResp); err != nil {
			logging.Infof(ctx, "<cros-test>: LRO RESPONSE unmarshalling error: %s", err.Error())
		}
	}

	cftCmdOrch.TestExecutionResponse = cftCmdOrch.TestExecutionResponse

	common.WriteProtoToStepLog(ctx, step, testResp, "test response")

	testLog := step.Log("Cros-test Log")
	common.AddFileContentsToLog(ctx, "log.txt", testContainer.TempDirLoc, "Reading cros-test log file.", testLog)
	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) PublishResultsToGCS(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Publish Results to GCS")
	var err error
	defer func() { step.End(err) }()

	// Start GCS Container
	testImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-publish"]
	if !ok {
		return fmt.Errorf("Could not find cros-publish container info")
	}
	testImagePath, err := common.CreateImagePath(ctx, testImageInfo)
	if err != nil {
		return errors.Annotate(err, "Publish to GCS err").Err()
	}

	gcsPublishContainer := &cmds.CrosGcsPublishContainer{ContainerImage: testImagePath, ServiceAcctCredsFileDir: "/creds/service_accounts", TestArtifactsDir: os.Getenv("TEMPDIR")}

	err = cmds.StartGcsPublishContainer(ctx, cftCmdOrch.CrosToolRunner, gcsPublishContainer)
	if err != nil {
		return errors.Annotate(err, "Start gcs publish container err").Err()
	}

	// Get gcs publish container
	getGcsPublishContainerReq := test_api.GetContainerRequest{Name: gcsPublishContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getGcsPublishContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get test container err for gcs-publish: ").Err()
	}

	// Connect to gcs server
	//testServerAddress := "[::]:43146"
	gcsPubishServerAddress := fmt.Sprintf("[::]:%s", cmds.CrosGcsPublishPort)
	gcsPublishClient, err := cmds.ConnectToGcsPublishService(ctx, gcsPubishServerAddress)
	if err != nil {
		return errors.Annotate(err, "Connect to test server err: ").Err()
	}

	// creds/service_accounts/skylab-drone.json
	// Publish to GCS
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: ""}
	gcsPath := &_go.StoragePath{HostType: _go.StoragePath_GS, Path: GetGsUrl()}
	serviceAcctsCredsFilePath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: "skylab-drone123.json"}
	gcsMetadata, err := anypb.New(&test_api.PublishGcsMetadata{GcsPath: gcsPath, ServiceAccountCredsFilePath: serviceAcctsCredsFilePath})
	if err != nil {
		return errors.Annotate(err, "Creating publish gcs metadata err: ").Err()
	}

	gcsPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: cftCmdOrch.TestExecutionResponse, Metadata: gcsMetadata}
	common.WriteProtoToStepLog(ctx, step, gcsPublishReq, "gcs publish request")
	gcsPublishOp, err := gcsPublishClient.Publish(ctx, gcsPublishReq, grpc.EmptyCallOption{})
	if err != nil {
		gcsPublishLog1 := step.Log("Cros-gcs-publish Log--1")
		common.AddFileContentsToLog(ctx, "log.txt", gcsPublishContainer.TempDirLoc, "Reading cros-gcs-publish log file.", gcsPublishLog1)
		return errors.Annotate(err, "cros-gcs-publish publish grpc err: ").Err()
	}

	for !gcsPublishOp.Done {
		logging.Infof(ctx, "<cros-gcs-publish>: !op.Done")
		time.Sleep(5 * time.Second)
	}

	gcsPublishLog := step.Log("Cros-gcs-publish Log")
	common.AddFileContentsToLog(ctx, "log.txt", gcsPublishContainer.TempDirLoc, "Reading cros-gcs-publish log file.", gcsPublishLog)

	gcsPublishResp := &test_api.PublishResponse{}

	switch x := gcsPublishOp.Result.(type) {
	case *longrunning.Operation_Error:
		logging.Infof(ctx, "<cros-gcs-publish>: LRO ERROR: %s", x.Error.Message)
		return fmt.Errorf(x.Error.Message)
	case *longrunning.Operation_Response:
		logging.Infof(ctx, "<cros-gcs-publish>: LRO RESPONSE: %s", x.Response)
		if err := x.Response.UnmarshalTo(gcsPublishResp); err != nil {
			logging.Infof(ctx, "<cros-gcs-publish>: LRO RESPONSE unmarshalling error: %s", err.Error())
		}
	}

	//cftCmdOrch.TestExecutionResponse = cftCmdOrch.TestExecutionResponse

	common.WriteProtoToStepLog(ctx, step, gcsPublishResp, "gcs publish response")

	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) PublishResultsToTKO(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Publish Results to TKO")
	var err error
	defer func() { step.End(err) }()

	// Start GCS Container
	testImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-publish"]
	if !ok {
		return fmt.Errorf("Could not find cros-publish container info")
	}
	testImagePath, err := common.CreateImagePath(ctx, testImageInfo)
	if err != nil {
		return errors.Annotate(err, "Publish to TKO err").Err()
	}

	//resultsSubDir := "cros-test/results"
	tkoPublishContainer := &cmds.CrosTkoPublishContainer{ContainerImage: testImagePath, TestResultsDir: filepath.Join(cftCmdOrch.CrosTestContainer.TempDirLoc, "cros-test/results")}

	err = cmds.StartTkoPublishContainer(ctx, cftCmdOrch.CrosToolRunner, tkoPublishContainer)
	if err != nil {
		return errors.Annotate(err, "Start tko publish container err").Err()
	}

	// Get tko publish container
	getTkoPublishContainerReq := test_api.GetContainerRequest{Name: tkoPublishContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getTkoPublishContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get test container err for tko-publish: ").Err()
	}

	// Connect to tko server
	//testServerAddress := "[::]:43146"
	tkoPubishServerAddress := fmt.Sprintf("[::]:%s", cmds.CrosTkoPublishPort)
	tkoPublishClient, err := cmds.ConnectToTkoPublishService(ctx, tkoPubishServerAddress)
	if err != nil {
		return errors.Annotate(err, "Connect to tko server err: ").Err()
	}

	// creds/service_accounts/skylab-drone.json
	// Publish to tko
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: filepath.Join(cmds.CrosTkoPublishTestArtifactsDir, "tauto/results-1-stub_ServerToClientPass")}
	swarmingTaksId := os.Getenv("SWARMING_TASK_ID")
	// # A swarming task may have multiple attempts ("runs").
	// # The swarming task ID always ends in "0", e.g. "123456789abcdef0".
	// # The corresponding runs will have IDs ending in "1", "2", etc., e.g. "123456789abcdef1".
	// # All attempts should be recorded under same job ending with 0.
	// # This also maintains parity with non-CTR(phosphorus) runs.
	formattedSwarmignTaskId := swarmingTaksId[:len(swarmingTaksId)-1]
	jobName := fmt.Sprintf("swarming-%s0", formattedSwarmignTaskId)
	//serviceAcctsCredsFilePath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: "skylab-drone123.json"}
	tkoMetadata, err := anypb.New(&test_api.PublishTkoMetadata{JobName: jobName})
	if err != nil {
		return errors.Annotate(err, "Creating publish tko metadata err: ").Err()
	}

	tkoPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: cftCmdOrch.TestExecutionResponse, Metadata: tkoMetadata}
	common.WriteProtoToStepLog(ctx, step, tkoPublishReq, "tko publish request")
	tkoPublishOp, err := tkoPublishClient.Publish(ctx, tkoPublishReq, grpc.EmptyCallOption{})
	if err != nil {
		tkoPublishLog1 := step.Log("Cros-tko-publish Log--1")
		common.AddFileContentsToLog(ctx, "log.txt", tkoPublishContainer.TempDirLoc, "Reading cros-tko-publish log file.", tkoPublishLog1)
		return errors.Annotate(err, "cros-tko-publish publish grpc err: ").Err()
	}

	for !tkoPublishOp.Done {
		logging.Infof(ctx, "<cros-tko-publish>: !op.Done")
		time.Sleep(5 * time.Second)
	}

	tkoPublishLog := step.Log("Cros-tko-publish Log")
	common.AddFileContentsToLog(ctx, "log.txt", tkoPublishContainer.TempDirLoc, "Reading cros-tko-publish log file.", tkoPublishLog)

	tkoPublishResp := &test_api.PublishResponse{}

	switch x := tkoPublishOp.Result.(type) {
	case *longrunning.Operation_Error:
		logging.Infof(ctx, "<cros-tko-publish>: LRO ERROR: %s", x.Error.Message)
		return fmt.Errorf(x.Error.Message)
	case *longrunning.Operation_Response:
		logging.Infof(ctx, "<cros-tko-publish>: LRO RESPONSE: %s", x.Response)
		if err := x.Response.UnmarshalTo(tkoPublishResp); err != nil {
			logging.Infof(ctx, "<cros-tko-publish>: LRO RESPONSE unmarshalling error: %s", err.Error())
		}
	}

	//cftCmdOrch.TestExecutionResponse = cftCmdOrch.TestExecutionResponse

	common.WriteProtoToStepLog(ctx, step, tkoPublishResp, "tko publish response")

	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) PublishResultsToRDB(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Publish Results to RDB")
	var err error
	defer func() { step.End(err) }()

	// Start GCS Container
	testImageInfo, ok := cftCmdOrch.ContainerImageMap.GetImages()["cros-publish"]
	if !ok {
		return fmt.Errorf("Could not find cros-publish container info")
	}
	testImagePath, err := common.CreateImagePath(ctx, testImageInfo)
	if err != nil {
		return errors.Annotate(err, "Publish to RDB err").Err()
	}

	//resultsSubDir := "cros-test/results"
	rdbPublishContainer := &cmds.CrosRdbPublishContainer{ContainerImage: testImagePath}

	err = cmds.StartRdbPublishContainer(ctx, cftCmdOrch.CrosToolRunner, rdbPublishContainer)
	if err != nil {
		return errors.Annotate(err, "Start rdb publish container err").Err()
	}

	// Get rdb publish container
	getTkoPublishContainerReq := test_api.GetContainerRequest{Name: rdbPublishContainer.Name}
	_, err = cftCmdOrch.CrosToolRunner.GetContainer(ctx, getTkoPublishContainerReq)
	if err != nil {
		return errors.Annotate(err, "Get test container err for rdb-publish: ").Err()
	}

	// Connect to rdb server
	//testServerAddress := "[::]:43146"
	rdbPubishServerAddress := fmt.Sprintf("[::]:%s", cmds.CrosRdbPublishPort)
	rdbPublishClient, err := cmds.ConnectToTkoPublishService(ctx, rdbPubishServerAddress)
	if err != nil {
		return errors.Annotate(err, "Connect to rdb server err: ").Err()
	}

	// creds/service_accounts/skylab-drone.json
	// Publish to rdb
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: filepath.Join(cmds.CrosTkoPublishTestArtifactsDir, "tauto/results-1-stub_ServerToClientPass")}
	swarmingTaksId := os.Getenv("SWARMING_TASK_ID")
	// # A swarming task may have multiple attempts ("runs").
	// # The swarming task ID always ends in "0", e.g. "123456789abcdef0".
	// # The corresponding runs will have IDs ending in "1", "2", etc., e.g. "123456789abcdef1".
	// # All attempts should be recorded under same job ending with 0.
	// # This also maintains parity with non-CTR(phosphorus) runs.
	//formattedSwarmignTaskId := swarmingTaksId[:len(swarmingTaksId)-1]
	//jobName := fmt.Sprintf("swarming-%s0", formattedSwarmignTaskId)
	//serviceAcctsCredsFilePath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: "skylab-drone123.json"}

	testResultProto := common.GetMockedTestResultProto()
	stainlessUrl := ""

	currentInvocationId := fmt.Sprintf("invocations/task-chromeos-swarming.appspot.com-%s", swarmingTaksId)
	rdbMetadata, err := anypb.New(&test_api_metadata.PublishRdbMetadata{CurrentInvocationId: currentInvocationId, TestResult: testResultProto, StainlessUrl: stainlessUrl})
	if err != nil {
		return errors.Annotate(err, "Creating publish rdb metadata err: ").Err()
	}

	common.WriteProtoToJsonFile(ctx, rdbPublishContainer.TempDirLoc, "testResult.json", testResultProto)

	rdbPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: nil, Metadata: rdbMetadata}
	common.WriteProtoToStepLog(ctx, step, rdbPublishReq, "rdb publish request")
	rdbPublishOp, err := rdbPublishClient.Publish(ctx, rdbPublishReq, grpc.EmptyCallOption{})
	if err != nil {
		rdbPublishLog1 := step.Log("Cros-rdb-publish Log--1")
		rdbPublishLog2 := step.Log("testResult.json")
		rdbPublishLog3 := step.Log("testResult1.json")
		rdbPublishLog4 := step.Log("testResult2.json")
		common.AddFileContentsToLog(ctx, "log.txt", rdbPublishContainer.TempDirLoc, "Reading cros-rdb-publish log file.", rdbPublishLog1)
		common.AddFileContentsToLog(ctx, "testResult.json", rdbPublishContainer.TempDirLoc, "Reading cros-rdb-publish test-result file.", rdbPublishLog2)
		common.AddFileContentsToLog(ctx, "testResult1.json", rdbPublishContainer.TempDirLoc, "Reading cros-rdb-publish test-result file.", rdbPublishLog3)
		common.AddFileContentsToLog(ctx, "testResult2.json", rdbPublishContainer.TempDirLoc, "Reading cros-rdb-publish test-result file.", rdbPublishLog4)
		return errors.Annotate(err, "cros-rdb-publish publish grpc err: ").Err()
	}

	for !rdbPublishOp.Done {
		logging.Infof(ctx, "<cros-rdb-publish>: !op.Done")
		time.Sleep(5 * time.Second)
	}

	rdbPublishLog := step.Log("Cros-rdb-publish Log")
	common.AddFileContentsToLog(ctx, "log.txt", rdbPublishContainer.TempDirLoc, "Reading cros-rdb-publish log file.", rdbPublishLog)

	rdbPublishResp := &test_api.PublishResponse{}

	switch x := rdbPublishOp.Result.(type) {
	case *longrunning.Operation_Error:
		logging.Infof(ctx, "<cros-rdb-publish>: LRO ERROR: %s", x.Error.Message)
		return fmt.Errorf(x.Error.Message)
	case *longrunning.Operation_Response:
		logging.Infof(ctx, "<cros-rdb-publish>: LRO RESPONSE: %s", x.Response)
		if err := x.Response.UnmarshalTo(rdbPublishResp); err != nil {
			logging.Infof(ctx, "<cros-rdb-publish>: LRO RESPONSE unmarshalling error: %s", err.Error())
		}
	}

	//cftCmdOrch.TestExecutionResponse = cftCmdOrch.TestExecutionResponse

	common.WriteProtoToStepLog(ctx, step, rdbPublishResp, "rdb publish response")

	return nil
}

func (cftCmdOrch *CftCmdOrchestrator) PublishResults(ctx context.Context) error {
	step, ctx := build.StartStep(ctx, "CrosToolRunner: Publish results")
	var err error
	defer func() { step.End(err) }()
	// publish test results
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
	common.WriteProtoToStepLog(ctx, step, &testFinderInput, "request")
	common.LogExecutionDetails(ctx, step, strings.Split(mockCmd, " "))
	common.WriteProtoToStepLog(ctx, step, &testFinderInput, "response")
}

func GetGsUrl() string {
	return fmt.Sprintf("%s/%s/%s", GsRoot, time.Now().Format("2006-01-02"), uuid.New().String())
}
