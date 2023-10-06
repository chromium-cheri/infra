// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executions

import (
	"container/list"
	"context"
	"fmt"
	"log"
	"path"

	"go.chromium.org/chromiumos/config/go/test/api"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/tools/crostoolrunner"
	"infra/cros/cmd/ctpv2/data"
	"infra/cros/cmd/ctpv2/internal/configs"

	"go.chromium.org/luci/common/errors"
)

// LocalBuildExecution represents build executions.
func LocalBuildExecution(logPath, inputPath, ctrCipdVersion, dockerKeyFile string) {
	common.GlobalTempDir = path.Join(logPath, common.CreateUniquePrefixedName("ctpv2-logs"))
	emptyBuild := &buildbucketpb.Build{}
	build_state, ctx, err := build.Start(context.Background(), emptyBuild)
	if err != nil {
		fmt.Printf("Failed to start local build, %s", err)
		return
	}

	logCfg := common.LoggerConfig{Out: log.Default().Writer()}
	ctx = logCfg.Use(ctx)
	defer func() {
		build_state.End(err)
		logCfg.DumpStepsToFolder(common.GlobalTempDir)
	}()

	input := &api.CTPv2Request{}
	if err := common.UnmarshalProtoFromJsonFile(ctx, inputPath, input); err != nil {
		logging.Infof(ctx, "%s", err)
	}
	logging.Infof(ctx, "have input %v", input)
	logging.Infof(ctx, "have ctr version %s", ctrCipdVersion)

	resp, err := executeFiltersInLocalBuild(ctx, input, ctrCipdVersion, dockerKeyFile, build_state)
	if err != nil {
		logging.Infof(ctx, "error found: %s", err)
		build_state.SetSummaryMarkdown(err.Error())
	}
	logging.Infof(ctx, "have response: %v", resp)
}

func executeFiltersInLocalBuild(
	ctx context.Context,
	req *api.CTPv2Request,
	ctrCipdVersion,
	dockerKeyFile string,
	buildState *build.State) (*api.CTPv2Response, error) {

	var err error
	step, ctx := build.StartStep(ctx, "Execute local CTPv2")
	defer func() {
		if err != nil {
			logging.Infof(ctx, "%s", err)
		}
		step.End(err)
	}()

	// Validation
	if ctrCipdVersion == "" {
		return nil, fmt.Errorf("Cros-tool-runner cipd version cannot be empty for hw test execution.")
	}

	// Create ctr
	ctrCipdInfo := crostoolrunner.CtrCipdInfo{
		Version:        ctrCipdVersion,
		CtrCipdPackage: common.CtrCipdPackage,
	}

	ctr := &crostoolrunner.CrosToolRunner{
		CtrCipdInfo:       ctrCipdInfo,
		EnvVarsToPreserve: []string{},
	}

	executorCfg := configs.NewExecutorConfig(ctr, nil)
	cmdCfg := configs.NewCommandConfig(executorCfg)

	sk := &data.FilterStateKeeper{
		CtpV2Req:              req,
		DockerKeyFileLocation: dockerKeyFile,
		Ctr:                   ctr,
		ContainerInfoQueue:    list.New(),
	}

	// Generate config
	ctpv2Config := configs.NewCtpv2ExecutionConfig(getTotalFilters(req, common.DefaultKarbonFilterNames, common.DefaultKoffeeFilterNames), configs.LuciBuildFilterExecutionConfigType, cmdCfg, sk)
	err = ctpv2Config.GenerateConfig(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "error during generating filter configs: ").Err()
	}

	// Execute config
	err = ctpv2Config.Execute(ctx)
	if err != nil {
		return sk.CtpV2Response, errors.Annotate(err, "error during executing hw test configs: ").Err()
	}

	return sk.CtpV2Response, nil
}
