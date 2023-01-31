// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package test

import (
	"context"
	"fmt"
	"os"
	"path"
	"strconv"

	"github.com/maruel/subcommands"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/google.golang.org/google/chromeos/moblab"
	"infra/cros/cmd/satlab/internal/site"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/platform/dev-util/src/chromiumos/ctp/builder"
	"google.golang.org/api/option"
	moblabpb "google.golang.org/genproto/googleapis/chromeos/moblab/v1beta1"
)

// RunSuiteCmd is the implementation of the "satlab run suite" command.
var RunSuiteCmd = &subcommands.Command{
	UsageLine: "suite [options ...]",
	ShortDesc: "execute a test suite",
	CommandRun: func() subcommands.CommandRun {
		c := &runSuite{}
		registerRunSuiteFlags(c)
		return c
	},
}

// DeleteDUT holds the arguments that are needed for the delete DUT command.
type runSuite struct {
	runSuiteFlags
}

// Run attempts to delete a DUT and returns an exit status.
func (c *runSuite) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the run command.
func (c *runSuite) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {

	if c.board != "" && c.milestone != "" && c.build != "" && c.suite != "" {

		ctx := context.Background()
		bucketPath := os.Getenv("GCS_BUCKET_PATH")

		StageImageToBucket(ctx, c.board, c.model, c.build, bucketPath)

		ScheduleBuild(ctx, c.suite, c.board, c.model, c.build, c.milestone, bucketPath)

	}
	return nil
}

func ScheduleBuild(ctx context.Context, suiteName string, board string, model string, build string, milestone string, bucketName string) (string, error) {
	var tp *test_platform.Request_TestPlan
	tp = builder.TestPlanForSuites([]string{suiteName})

	// fetch droneId of local Satlab box and construct Dimensions
	drone, err := commands.GetDockerHostBoxIdentifier()
	drone = fmt.Sprintf("satlab-%s", drone)
	dims := map[string]string{"drone": drone}

	image := fmt.Sprintf("%s-release/R%s-%s", board, milestone, build)

	builderId := &buildbucketpb.BuilderID{
		Project: "crostest-external",
		Bucket:  "crostest_external",
		Builder: "cros_test_platform",
	}

	ctp := &builder.CTPBuilder{
		Image:       image,
		Board:       board,
		Model:       model,
		Pool:        "xolabs-satlab",
		TestPlan:    tp,
		BuilderID:   builderId,
		Dimensions:  dims,
		ImageBucket: bucketName,
		AuthOptions: &site.DefaultAuthOptions,
	}

	ctpBuild, err := ctp.ScheduleCTPBuild(ctx)
	if err != nil {
		return "ctp.ScheduleCTPBuild", err
	}
	// fmt.Println("artifactName: ", artifactName)
	// fmt.Println("\n\nCTP Builder: ", ctp)
	// fmt.Println("\n\nScheduleCTPBuild: ", build)
	//fmt.Println("TestPlan: ", tp)
	//fmt.Println("\nbuild.Id: ", build.Id)
	fmt.Printf("\n-- BUILD LINK --\nhttps://ci.chromium.org/ui/b/%s\n\n", strconv.Itoa(int(ctpBuild.Id)))

	return "", nil
}

func StageImageToBucket(ctx context.Context, board string, model string, build string, bucketName string) (string, error) {
	fmt.Println("stage to bucket...")
	buildTarget := buildTargetParent(board, model)
	artifactName := fmt.Sprintf("%s/builds/%s/artifacts/%s", buildTarget, build, bucketName)
	stageReq := &moblabpb.StageBuildRequest{
		Name: artifactName,
	}

	c, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile("/home/satlab/keys/service_account_s4p.json"))
	if err != nil {
		return "moblab.NewBuildClient", err
	}
	_, err = c.StageBuild(ctx, stageReq)
	if err != nil {
		return "moblab.StageBuild", err
	}

	var stageStatus *moblabpb.CheckBuildStageStatusResponse
	count := 10
	for {
		count--
		req := &moblabpb.CheckBuildStageStatusRequest{
			Name: artifactName,
		}
		stageStatus, err = c.CheckBuildStageStatus(ctx, req)
		if err != nil {
			return "", err
		}
		if stageStatus.IsBuildStaged {
			break
		}
		if count == 0 {
			return "", fmt.Errorf("stage not completed within 10 retries")
		}
	}
	destPath := stageStatus.StagedBuildArtifact.Path

	fmt.Printf("Artifacts staged to %s", path.Join(bucketName, destPath))
	return destPath, nil
}

func buildTargetParent(board string, model string) string {
	artifactName := fmt.Sprintf("buildTargets/%s/models/%s", board, model)
	return artifactName
}
