// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"os"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner/steps"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/configs"
	"infra/cros/cmd/cros_test_runner/internal/data"
	"infra/cros/cmd/cros_test_runner/internal/tools/crostoolrunner"
	"infra/cros/cmd/cros_test_runner/protos"
)

func main() {
	initialBuild := &buildbucketpb.Build{}
	file, err := ioutil.ReadFile("/usr/local/google/home/cdelagarza/cr-infra-go-area/infra/go/src/infra/cros/cmd/cros_test_runner/input.json")
	if err != nil {
		println(err)
	}
	unmarshaler := jsonpb.Unmarshaler{AllowUnknownFields: true}
	if err := unmarshaler.Unmarshal(bytes.NewReader(file), initialBuild); err != nil {
		fmt.Printf("%s\n", err)
	}

	build_state, ctx, err := build.Start(context.Background(), initialBuild)
	buffer := new(bytes.Buffer)
	multiwriter := io.MultiWriter(log.Default().Writer(), buffer)
	logCfg := common.LoggerConfig{Out: multiwriter}

	ctx = logCfg.Use(ctx)

	defer func() {
		build_state.End(err)
		logCfg.DumpStepsToFolder("/usr/local/google/home/cdelagarza/cr-infra-go-area/infra/go/src/infra/cros/cmd/cros_test_runner")
		// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 	fmt.Fprintf(w, "Hello!")
		// })

		// if err := http.ListenAndServe(":3000", nil); err != nil {
		// 	panic(err)
		// }
	}()
	if err != nil {
		fmt.Printf("%s\n", err)
	}

	// Set input property reader functions
	var ctrCipdInfoReader func(context.Context) *protos.CipdVersionInfo
	build.MakePropertyReader(common.HwTestCtrInputPropertyName, &ctrCipdInfoReader)
	input := &steps.RunTestsRequest{
		CftTestRequest: &skylab_test_runner.CFTTestRequest{},
	}

	var inInterface map[string]interface{}
	inrec, _ := json.Marshal(initialBuild.Input.Properties)
	json.Unmarshal(inrec, &inInterface)

	testRequest, _ := json.Marshal(inInterface["cft_test_request"])
	cftTestReqeust := &skylab_test_runner.CFTTestRequest{}
	reader := bytes.NewReader(testRequest)
	jsonpb.Unmarshal(reader, cftTestReqeust)

	if err := executeLocalTests(ctx, cftTestReqeust, "prod"); err != nil {
		fmt.Printf("%s\n", err)
		return
	}

	return

	// Set output props writer functions
	var writeOutputProps func(*steps.RunTestsResponse)
	var mergeOutputProps func(*steps.RunTestsResponse)

	println("outside")
	build.Main(input, &writeOutputProps, &mergeOutputProps,
		func(ctx context.Context, args []string, st *build.State) error {
			println("inside")
			log.SetFlags(log.LstdFlags | log.Lshortfile | log.Lmsgprefix)
			logging.Infof(ctx, "have input %v", input)
			ctrCipdInfo := ctrCipdInfoReader(ctx)
			logging.Infof(ctx, "have ctr info: %v", ctrCipdInfo)
			logging.Infof(ctx, "ctr label: %s", ctrCipdInfo.GetVersion().GetCipdLabel())
			err := executeHwTests(ctx, input.CftTestRequest, ctrCipdInfo.GetVersion().GetCipdLabel())
			if err != nil {
				logging.Infof(ctx, "error found: %s", err)
			}

			// TODO (azrahman): write output properties
			return err
		},
	)
}

// executeLocalTests executes local tests
func executeLocalTests(ctx context.Context, req *skylab_test_runner.CFTTestRequest, ctrCipdVersion string) error {
	// Validation
	if ctrCipdVersion == "" {
		return fmt.Errorf("Cros-tool-runner cipd version cannot be empty for hw test execution.")
	}

	// Create ctr
	ctrCipdInfo := crostoolrunner.CtrCipdInfo{
		Version:        ctrCipdVersion,
		CtrCipdPackage: common.CtrCipdPackage,
	}

	ctr := &crostoolrunner.CrosToolRunner{
		CtrCipdInfo:       ctrCipdInfo,
		EnvVarsToPreserve: configs.GetHwConfigsEnvVars(),
	}

	// Create configs
	metadataContainers := req.GetContainerMetadata().GetContainers()
	metadataKey := req.GetPrimaryDut().GetContainerMetadataKey()
	metadataMap, ok := metadataContainers[metadataKey]
	if !ok {
		return fmt.Errorf("Provided key %q does not exist in provided container metadata.", metadataKey)
	}
	containerImagesMap := metadataMap.GetImages()
	containerCfg := configs.NewCftContainerConfig(ctr, containerImagesMap)
	executorCfg := configs.NewExecutorConfig(ctr, containerCfg)
	cmdCfg := configs.NewCommandConfig(executorCfg)

	// Create state keeper
	sk := &data.LocalTestStateKeeper{}
	sk.CftTestRequest = req
	sk.Ctr = ctr
	sk.DockerKeyFileLocation = ""
	sk.HostName = "chromeos2-row7-rack7-host2"

	// Generate config
	hwTestConfig := configs.NewTestExecutionConfig(configs.LocalTestExecutionConfigType, cmdCfg, sk)
	err := hwTestConfig.GenerateConfig(ctx)
	if err != nil {
		return errors.Annotate(err, "error during generating hw test configs: ").Err()
	}

	// Execute config
	err = hwTestConfig.Execute(ctx)
	if err != nil {
		return errors.Annotate(err, "error during executing hw test configs: ").Err()
	}

	step, ctx := build.StartStep(ctx, "This is a test")
	testLog := step.Log("test-log")
	if _, err := testLog.Write([]byte("Here is a string.....")); err != nil {
		fmt.Printf("%s\n", err)
	}
	defer func() { step.End(nil) }()

	return nil
}

// executeHwTests executes hw tests
func executeHwTests(ctx context.Context, req *skylab_test_runner.CFTTestRequest, ctrCipdVersion string) error {
	// Validation
	if ctrCipdVersion == "" {
		return fmt.Errorf("Cros-tool-runner cipd version cannot be empty for hw test execution.")
	}

	// Create ctr
	ctrCipdInfo := crostoolrunner.CtrCipdInfo{
		Version:        ctrCipdVersion,
		CtrCipdPackage: common.CtrCipdPackage,
	}

	ctr := &crostoolrunner.CrosToolRunner{
		CtrCipdInfo:       ctrCipdInfo,
		EnvVarsToPreserve: configs.GetHwConfigsEnvVars(),
	}

	step, ctx := build.StartStep(ctx, "This is a test")
	testLog := step.Log("test-log")
	if _, err := testLog.Write([]byte("Here is a string.....")); err != nil {
		fmt.Printf("%s\n", err)
	}
	defer func() { step.End(nil) }()

	// Create configs
	metadataContainers := req.GetContainerMetadata().GetContainers()
	metadataKey := req.GetPrimaryDut().GetContainerMetadataKey()
	metadataMap, ok := metadataContainers[metadataKey]
	if !ok {
		return fmt.Errorf("Provided key %q does not exist in provided container metadata.", metadataKey)
	}
	containerImagesMap := metadataMap.GetImages()
	containerCfg := configs.NewCftContainerConfig(ctr, containerImagesMap)
	executorCfg := configs.NewExecutorConfig(ctr, containerCfg)
	cmdCfg := configs.NewCommandConfig(executorCfg)

	// Create state keeper
	gcsurl := configs.GetHwConfigsGcsUrl()
	sk := &data.HwTestStateKeeper{CftTestRequest: req, Ctr: ctr, DockerKeyFileLocation: common.LabDockerKeyFileLocation, GcsPublishSrcDir: os.Getenv("TEMPDIR"), GcsUrl: gcsurl, StainlessUrl: configs.GetHwConfigsStainlessUrl(gcsurl)}

	// Generate config
	hwTestConfig := configs.NewTestExecutionConfig(configs.HwTestExecutionConfigType, cmdCfg, sk)
	err := hwTestConfig.GenerateConfig(ctx)
	if err != nil {
		return errors.Annotate(err, "error during generating hw test configs: ").Err()
	}

	// Execute config
	err = hwTestConfig.Execute(ctx)
	if err != nil {
		return errors.Annotate(err, "error during executing hw test configs: ").Err()
	}
	return nil
}
