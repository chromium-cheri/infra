// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package data

import (
	"context"
	"errors"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"infra/libs/skylab/inventory"
	"infra/libs/skylab/request"
	"infra/libs/skylab/worker"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	goconfig "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/config"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/buildbucket"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/lucictx"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// These constants are configured from various CTP req params that we do not
// want to depend on for ctpv2. So hardcoding them for now so that they are in
// one place. And later may move to new input params for ctpv2 or configs.
// TODO (azrahman): revisit this.
const (
	DefaultTimeout = 8 * time.Hour // Intentionally put a large number for now so
	// that reqs don't timeout due to this.

)

type BBTask struct {
	BBClient         *buildbucketpb.BuildsClient
	BuilderId        *buildbucketpb.BuilderID
	RequestArgs      *request.Args
	CanOutliveParent bool
	BuildRequest     *buildbucketpb.ScheduleBuildRequest

	ScheduledBuild *buildbucketpb.Build
	RetryCount     int // Not used for now
}

func (task *BBTask) GenerateReq(ctx context.Context, hwDef *testapi.SwarmingDefinition, testCases []*testapi.CTPTestCase, build *build.State, suiteInfo *testapi.SuiteInfo) (*buildbucketpb.ScheduleBuildRequest, error) {
	var err error
	if task.BBClient == nil {
		return nil, errors.New("BB client is nil")
	}
	if task.BuilderId == nil {
		return nil, errors.New("BuilderId is nil")
	}

	// Create bb request
	task.RequestArgs, _ = GenerateArgs(ctx, hwDef, testCases, build, suiteInfo)
	req, err := task.RequestArgs.NewBBRequest(task.BuilderId)
	if err != nil {
		return nil, err
	}

	bbCtx := lucictx.GetBuildbucket(ctx)

	if bbCtx != nil && bbCtx.GetScheduleBuildToken() != "" && bbCtx.GetScheduleBuildToken() != buildbucket.DummyBuildbucketToken {
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(buildbucket.BuildbucketTokenHeader, bbCtx.ScheduleBuildToken))

		// Decide if the child can outlive its parent or not.
		if task.CanOutliveParent {
			req.CanOutliveParent = buildbucketpb.Trinary_YES
		}
	}

	task.BuildRequest = req

	return req, nil

}

func (task *BBTask) ScheduleBuild(ctx context.Context, hwDef *testapi.SwarmingDefinition, testCases []*testapi.CTPTestCase, build *build.State, suiteInfo *testapi.SuiteInfo) error {
	buildReq, err := task.GenerateReq(ctx, hwDef, testCases, build, suiteInfo)
	if err != nil {
		return err
	}

	task.ScheduledBuild, err = (*task.BBClient).ScheduleBuild(ctx, buildReq)
	if err != nil {
		return err
	}

	logging.Infof(ctx, "build scheduled with buildbucket id: %d", task.ScheduledBuild.GetId())

	return nil
}

func generateReqName(board string, build string, suiteName string) string {
	retVal := board
	if build != "" {
		retVal += fmt.Sprintf("-%s", build)
	}
	if suiteName != "" {
		retVal += fmt.Sprintf(".%s", suiteName)
	}
	return retVal
}

func GenerateArgs(ctx context.Context, hwDef *testapi.SwarmingDefinition, testCases []*testapi.CTPTestCase, build *build.State, suiteInfo *testapi.SuiteInfo) (*request.Args, error) {

	suiteName := suiteInfo.GetSuiteRequest().GetTestSuite().Name
	keyvals := make(map[string]string)
	keyvals["suite"] = suiteName
	keyvals["label"] = suiteName

	cmd := &worker.Command{
		ClientTest:      false,
		Deadline:        time.Now().Add(DefaultTimeout), // Deadline should come from input (add it)
		Keyvals:         keyvals,
		OutputToIsolate: true,
		TaskName:        suiteName, // 111: was test name in ctpv1
		//TestArgs:        "bar", // TODO (azrahman): add test args support when
		// ctpv2 supports it
	}

	// This was retrieved from input in ctpv1 but turns out this was always the same.
	logdogConfig := &config.Config_SkylabWorker{
		LuciProject: "chromeos",
		LogDogHost:  "luci-logdog.appspot.com",
	}
	cmd.Config(wrap(logdogConfig))

	labels, _ := CreateLabels(hwDef)
	secondaryLabels, _ := CreateSecondaryLabels()

	freeformDims := []string{"dut_state:ready"} //[]string{"label-board:zork", "label-model:morphius", "dut_state:ready"}
	if hwDef.GetDutInfo().GetChromeos().GetHwid() != "" {
		freeformDims = append(freeformDims, fmt.Sprintf("hwid:%s", hwDef.GetDutInfo().GetChromeos().GetHwid()))
	}
	// TODO (azrahman): construct it from suite and build name.
	currBbid := build.Build().GetId()
	board := hwDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget()
	// TODO (azrahman): Figure out how to get build (cq/release/postsubmit) from MO response (print MO response to find out first)
	buildName := "cq"
	ctpRequestUIDTemplate := "TestPlanRuns/%d/%s"
	//parentRequestUID := "TestPlanRuns/8771381664436298765/drallion-cq.hw.bvt-tast-cq"
	parentRequestUID := fmt.Sprintf(ctpRequestUIDTemplate, currBbid, generateReqName(board, buildName, suiteName))

	provisionableDims, _ := CreateProvisionableDimensions()
	cftTestRequest, _ := CreateCftTestRequest(ctx, hwDef, testCases, suiteInfo, parentRequestUID, currBbid)

	args := &request.Args{
		Cmd:                              *cmd,
		SchedulableLabels:                labels,
		SecondaryDevicesLabels:           secondaryLabels,
		Dimensions:                       freeformDims,     // Freeform attributes from input (Is this really being used in practice?)
		ParentTaskID:                     "",               // Parent swarming id (NewInput)
		ParentRequestUID:                 parentRequestUID, // From build tag (NewInput)
		Priority:                         10,               // Not required
		ProvisionableDimensions:          provisionableDims,
		ProvisionableDimensionExpiration: time.Minute, // Hardcoded constant
		StatusTopic:                      "",          // Config Input
		SwarmingTags:                     CreateSwarmingTags(),
		SwarmingPool:                     "DUT_POOL_QUOTA", // Input
		TestRunnerRequest:                nil,              // Always nil?
		CFTTestRunnerRequest:             cftTestRequest,
		CFTIsEnabled:                     true,          // Always true?
		Timeout:                          2 * time.Hour, // from input MaximumDuration for each request (NewInput)
		Experiments:                      build.Build().GetInput().Experiments,
		GerritChanges:                    build.Build().GetInput().GerritChanges,
		ResultsConfig:                    nil, // TODO (azrahman): Input (NewInput)
	}

	return args, nil
}

// func GetGcsPath(suiteInfo *testapi.SuiteInfo, board string){
// 	for _, targetReq := range suiteInfo.GetSuiteMetadata().GetTargetRequirements(){
// 		if targetReq.GetHwRequirements().GetHwDefinition()
// 	}
// }
// How to get the gcs path properly here?

func CreateCftTestRequest(ctx context.Context, hwDef *testapi.SwarmingDefinition, testCases []*testapi.CTPTestCase, suiteInfo *testapi.SuiteInfo, parentRequestUID string, currBbid int64) (*skylab_test_runner.CFTTestRequest, error) {
	deadline := timestamppb.New(time.Now().Add(2 * time.Hour))
	// parentRequestUID := "TestPlanRuns/8771381664436298765/drallion-cq.hw.bvt-tast-cq"
	//var parentBuildId int64 = 8771381664436235537

	buildTarget := hwDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget()
	modelName := hwDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget()
	dutModel := &labapi.DutModel{
		BuildTarget: buildTarget,
		ModelName:   modelName,
	}

	// TODO (azrahman): Once gcspath connection is figured out, delete this part ----
	mockedBoard := buildTarget
	gcsPath := ""
	if buildTarget == "eve" {
		gcsPath = "gs://chromeos-image-archive/eve-release/R122-15740.0.0"
	} else if buildTarget == "coral" {
		gcsPath = "gs://chromeos-image-archive/coral-release/R122-15740.0.0"
	} else {
		return nil, fmt.Errorf("buildTarget didn't match. found %s", buildTarget)
	}
	// -------
	containerGcsPath := gcsPath + common.ContainerMetadataPath
	// contInfo, err := common.FetchImageData(ctx, mockedBoard, gcsPath)
	// if err != nil {
	// 	logging.Infof(ctx, "error while fetching image data: %s", err)
	// }
	client, err := common.NewStorageClientWithDefaultAccount(ctx)
	if err != nil {
		logging.Infof(ctx, "error while creating new storage client: %s", err)
		return nil, err
	}
	tempRootDir := os.Getenv("TEMPDIR")
	urlPath, err := common.GetUrlPath(containerGcsPath)
	if err != nil {
		logging.Infof(ctx, "error while gettting url path: %s", err)
		return nil, err
	}
	localFilePath := path.Join(tempRootDir, urlPath)
	err = os.MkdirAll(filepath.Dir(localFilePath), os.ModePerm)
	if err != nil {
		logging.Infof(ctx, "error while making local dir: %s", err)
		return nil, err
	}

	logging.Infof(ctx, "local path: %s", localFilePath)
	if common.CheckIfFileExists(localFilePath) != nil {
		err = common.DownloadFile(ctx, client, containerGcsPath, localFilePath)
		if err != nil {
			logging.Infof(ctx, "error while downloading file: %s", err)
			return nil, err
		}
	} else {
		logging.Infof(ctx, "file already exists")
	}
	logging.Infof(ctx, "gcs post")

	containerMetadata_real := &api.ContainerMetadata{}
	err = common.ReadProtoJsonFile(ctx, localFilePath, containerMetadata_real)
	if err != nil {
		logging.Infof(ctx, "error while reading proto json file: %s", err)
		return nil, err
	}

	companionDuts := []*skylab_test_runner.CFTTestRequest_Device{}
	containerMetadata := &api.ContainerMetadata{Containers: map[string]*api.ContainerImageMap{buildTarget: {Images: containerMetadata_real.Containers[mockedBoard].Images}}}

	testCaseIds := []*testapi.TestCase_Id{}
	for _, testCase := range testCases {
		testCaseIds = append(testCaseIds, testCase.GetMetadata().GetTestCase().GetId())
	}
	testSuites := []*testapi.TestSuite{
		{
			Name: suiteInfo.GetSuiteRequest().GetTestSuite().GetName(),
			Spec: &testapi.TestSuite_TestCaseIds{
				TestCaseIds: &testapi.TestCaseIdList{
					TestCaseIds: testCaseIds,
				},
			},
		},
	}

	suiteName := suiteInfo.GetSuiteRequest().GetTestSuite().GetName()
	keyvals := make(map[string]string)
	// TODO (azrahman): look into how to set these properly
	keyvals["suite"] = suiteName                            // suite name
	keyvals["label"] = fmt.Sprintf("%s-shard-0", suiteName) // test name
	keyvals["build"] = "xyz/xyz"                            // Required for rdb-publish
	keyvals["build_target"] = buildTarget

	// TODO: remove hardcoded and populate this based on provision filter
	provisionState := &testapi.ProvisionState{

		SystemImage: &testapi.ProvisionState_SystemImage{
			SystemImagePath: &goconfig.StoragePath{
				HostType: goconfig.StoragePath_GS,
				Path:     gcsPath,
			},
		},
		ProvisionMetadata: nil,
	}

	cftTestRequest := &skylab_test_runner.CFTTestRequest{
		Deadline:         deadline,
		ParentRequestUid: parentRequestUID,
		ParentBuildId:    currBbid,
		PrimaryDut: &skylab_test_runner.CFTTestRequest_Device{
			DutModel:             dutModel,
			ProvisionState:       provisionState,
			ContainerMetadataKey: buildTarget,
		},
		CompanionDuts:                companionDuts,
		ContainerMetadata:            containerMetadata,
		TestSuites:                   testSuites,
		DefaultTestExecutionBehavior: test_platform.Request_Params_NON_CRITICAL,
		AutotestKeyvals:              keyvals,
		RunViaTrv2:                   true,
		StepsConfig:                  nil,
	}

	return cftTestRequest, nil
}

func CreateProvisionableDimensions() ([]string, error) {
	dims := []string{}
	// These from input
	// dimChromeOS      = "provisionable-cros-version"
	// dimFirmwareRO    = "provisionable-fwro-version"
	// dimFirmwareRW    = "provisionable-fwrw-version"
	// dimLacrosGCSPath = "provisionable-lacros-gcs-path"

	// if b := builds.ChromeOS; b != "" {
	// 	dims = append(dims, dimChromeOS+":"+b)
	// }
	// if b := builds.FirmwareRO; b != "" {
	// 	dims = append(dims, dimFirmwareRO+":"+b)
	// }
	// if b := builds.FirmwareRW; b != "" {
	// 	dims = append(dims, dimFirmwareRW+":"+b)
	// }
	// if b := builds.LacrosGCSPath; b != "" {
	// 	dims = append(dims, dimLacrosGCSPath+":"+b)
	// Post MVP provision filter should add these

	return dims, nil
}

func CreateKeyvals() map[string]string {
	keyvals := make(map[string]string)
	// TODO: add keyvals from input request (Different based on where it is coming from)
	// Ex: build_target
	// TODO (azrahman): fill these up properly
	keyvals["parent_job_id"] = "64ee1d0971181d11" // parent swarming task id from build tags (NewInput)

	// Base KVs: All these are from inputs
	keyvals["build"] = "xyz/R420-420420420"
	keyvals["fwrw_build"] = "" // NewInput?
	keyvals["fwro_build"] = "" // NewInput?

	// Others
	keyvals["suite"] = "" // suite name
	keyvals["label"] = "" // test name

	return keyvals

}

func CreateLabels(hwDef *testapi.SwarmingDefinition) (*inventory.SchedulableLabels, error) {
	labels := &inventory.SchedulableLabels{}

	// Gotta come back to this:
	// https://logs.chromium.org/logs/chromeos/led/azrahman_google.com/5553cf70b91da45971ba1857ead3fa96fed5297323cf7b084f5a07f9722ade50/+/u/ctpv2/u/step/24/log/2

	// 1. Get test.Dependencies and convert the autotest labels to dut labels (NewInput)
	// deps := g.Invocation.Test.Dependencies
	// flatDims := make([]string, len(deps))
	// for i, dep := range deps {
	// 	flatDims[i] = dep.Label
	// }
	// labels.Revert(flatDims)
	// Sol: 1) handle it ctpv2 via test_finder

	// 2. Add buildTarget and model (Possible from middle out response)
	// inv.Board, inv.Model
	// TODO: Handle non chromeos type
	board := strings.ToLower(hwDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget())
	model := strings.ToLower(hwDef.GetDutInfo().GetChromeos().GetDutModel().GetModelName())
	labels.Board = &board
	labels.Model = &model

	// TODO (azrahman): Adding hardcoded pool for now; get it from input
	labels.CriticalPools = append(labels.CriticalPools, inventory.SchedulableLabels_DUT_POOL_QUOTA)

	// 3. Add pool (input)
	// Critical/selfserve?

	// if p := g.Params.GetScheduling().GetPool(); p != nil {
	// 	switch v := p.(type) {
	// 	case *test_platform.Request_Params_Scheduling_ManagedPool_:
	// 		pool, ok := poolMap[v.ManagedPool]
	// 		if !ok {
	// 			return nil, errors.Reason("unknown managed pool %s", v.ManagedPool.String()).Err()
	// 		}
	// 		inv.CriticalPools = append(inv.CriticalPools, pool)
	// 	case *test_platform.Request_Params_Scheduling_UnmanagedPool:
	// 		inv.SelfServePools = append(inv.SelfServePools, v.UnmanagedPool)
	// 	default:
	// 		panic(fmt.Sprintf("unhandled scheduling type %#v", p))
	// 	}
	// }
	// Not doing it for now

	// 4. Add device stability?
	// if g.Params.GetHardwareAttributes().GetRequireStableDevice() {
	// 	*inv.Stability = true
	// }
	// (NewInput)

	return labels, nil
}

func CreateSecondaryLabels() ([]*inventory.SchedulableLabels, error) {

	// 1. Add secondary board and model

	// sds := g.Params.GetSecondaryDevices()
	// var sInvLabels []*inventory.SchedulableLabels
	// for _, sd := range sds {
	// 	il := inventory.NewSchedulableLabels()
	// 	if sd.GetSoftwareAttributes().GetBuildTarget() != nil {
	// 		*il.Board = sd.SoftwareAttributes.BuildTarget.Name
	// 	}
	// 	if sd.GetHardwareAttributes().GetModel() != "" {
	// 		*il.Model = sd.HardwareAttributes.Model
	// 	}
	// 	sInvLabels = append(sInvLabels, il)
	// }
	// return sInvLabels

	return []*inventory.SchedulableLabels{{}}, nil
}

func CreateSwarmingTags() []string {

	tags := []string{}
	// TODO: remove this
	tags = append(tags, "qs_account:"+"pupr")
	// tags := []string{
	// 	"luci_project:" + g.WorkerConfig.LuciProject,
	// 	"log_location:" + cmd.LogDogAnnotationURL,
	// }
	// // CTP "builds" triggered by `led` don't have a buildbucket ID.
	// if g.ParentBuildID != 0 {
	// 	tags = append(tags, "parent_buildbucket_id:"+strconv.FormatInt(g.ParentBuildID, 10))
	// }
	// tags = append(tags, "display_name:"+g.displayName(ctx, kv))
	// if qa := g.Params.GetScheduling().GetQsAccount(); qa != "" {
	// 	tags = append(tags, "qs_account:"+qa)
	// }

	// var reservedTags = map[string]bool{
	// 	"qs_account":   true,
	// 	"luci_project": true,
	// 	"log_location": true,
	// }

	// tags = append(tags, removeReservedTags(g.Params.GetDecorations().GetTags())...)
	// // Add primary/secondary DUTs board/model info in swarming tags for
	// // multi-DUTs result reporting purpose.
	// tags = append(tags, g.multiDutsTags()...)

	return tags
}

// func (g *Generator) multiDutsTags() []string {
// 	var tags []string
// 	if g.Params.GetSoftwareAttributes().GetBuildTarget() != nil {
// 		tags = append(tags, fmt.Sprintf("primary_board:%s", g.Params.SoftwareAttributes.BuildTarget.Name))
// 	}
// 	if g.Params.GetHardwareAttributes().GetModel() != "" {
// 		tags = append(tags, fmt.Sprintf("primary_model:%s", g.Params.HardwareAttributes.Model))
// 	}
// 	sds := g.Params.GetSecondaryDevices()
// 	var secondary_boards []string
// 	var secondary_models []string
// 	for _, sd := range sds {
// 		if sd.GetSoftwareAttributes().GetBuildTarget() != nil {
// 			secondary_boards = append(secondary_boards, sd.SoftwareAttributes.BuildTarget.Name)
// 		}
// 		if sd.GetHardwareAttributes().GetModel() != "" {
// 			secondary_models = append(secondary_models, sd.HardwareAttributes.Model)
// 		}
// 	}
// 	if len(secondary_boards) > 0 {
// 		boards := strings.Join(secondary_boards, ",")
// 		tags = append(tags, fmt.Sprintf("secondary_boards:%s", boards))
// 	}
// 	if len(secondary_models) > 0 {
// 		models := strings.Join(secondary_models, ",")
// 		tags = append(tags, fmt.Sprintf("secondary_models:%s", models))
// 	}
// 	return tags
// }

// So list of the new input items:
// 1. fwrw_build (Not now?)
// 2. fwro_build (Not now?)
// 3. Timeout for each request (Different based on where it is coming from; will have to investigate all the CTP callers) (MVP)
// 4. ParentTaskID (Build)
// 5. ParentRequestUID (Build)
// 6. GerritChanges? (Could be useful to show it what cl and patchset it ran for) (Build)
// 7. Build experiments? (Most probably not) (Build)
// 8. ResultsConfigs (MVP)
// 9. BaseKeyVals (Different based on where it is coming from; will have to investigate all the CTP callers) (Talk to Jesse and not do anything about it in MVP)
// 10. test args (how?: through suites (susch)? custom ctp filter?)
// 11. cq_stable in hw deps in ctpv2 (MVP)

// mvp support in ctpv2 request:
// 1. Deadline for each request  --> ScheduledMetadata/SuiteRequest
// 2. ResultsConfig --> ScheduledMetadata/SuiteRequest
// 3. TestArgs --> ScheduledMetadata/SuiteRequest
// 4. Cq_stable --> ScheduledMetadata/SuiteRequest
