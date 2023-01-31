// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package test

import (
	"context"
	"fmt"
	"os"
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

	if c.board != "" && c.milestone != "" && c.build != "" {
		ctx := context.Background()

		client, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile("/home/satlab/keys/service_account_s4p.json"))
		if err != nil {
			return fmt.Errorf("moblab.NewBuildClient: %v", err)
		}

		bucketPath := os.Getenv("GCS_BUCKET_PATH")
		buildTarget := buildTargetParent(c.board, c.model)
		artifactName := fmt.Sprintf("%s/builds/%s/artifacts/%s", buildTarget, c.build, bucketPath)
		req := &moblabpb.StageBuildRequest{Name: artifactName}

		op, err := client.StageBuild(ctx, req)
		if err != nil {
			return fmt.Errorf("moblab.StageBuild: %v", err)
		}

		resp, err := op.Wait(ctx)
		if err != nil {
			return fmt.Errorf("stageBuild.Wait: %v", err)
		}
		_ = resp

		var tp *test_platform.Request_TestPlan
		tp = builder.TestPlanForSuites([]string{"rlz"})
		//tp2 := builder.TestPlanForTests("", "tauto", []string{"performance_cuj_quick"})

		drone, err := commands.GetDockerHostBoxIdentifier()
		drone = fmt.Sprintf("satlab-%s", drone)
		builderId := &buildbucketpb.BuilderID{
			Project: "crostest-external",
			Bucket:  "crostest_external",
			Builder: "cros_test_platform",
		}

		dims := map[string]string{"drone": "satlab-0wgatfqi22088086"}

		ctp := &builder.CTPBuilder{
			Image:       "zork-release/R107-15117.103.0",
			Board:       "zork",
			Pool:        "xolabs-satlab",
			TestPlan:    tp,
			BuilderID:   builderId,
			Dimensions:  dims,
			AuthOptions: &site.DefaultAuthOptions,
		}

		build, err := ctp.ScheduleCTPBuild(ctx)
		if err != nil {
			return fmt.Errorf("ERROR ctp.ScheduleCTPBuild: %v", err)
		}
		fmt.Println("\nDRONE: ", drone)
		fmt.Println("\nbuilderId: ", builderId)
		//fmt.Println("\nCTP Builder: ", ctp)
		fmt.Println("\nScheduleCTPBuild: ", build)
		fmt.Println("\nTestPlan: ", tp)
		//fmt.Println("\nbuild.Id: ", build.Id)
		fmt.Println("\nartifactName: ", artifactName)
		fmt.Printf("\n-- BUILD LINK --\nhttps://ci.chromium.org/ui/b/%s\n\n", strconv.Itoa(int(build.Id)))
		return nil
	}

	return nil

}

func stageBuild() string {

	return ""
}

func buildTargetParent(board string, model string) string {
	return fmt.Sprintf("buildTargets/%s/models/%s", board, model)
}

/*
func StageToBucket(ctx context.Context, b Build, bucketName string) (string, error) {
	common.Infof("stage to bucket...")
	buildTarget := buildTargetParent(b.Board)
	artifactName := fmt.Sprintf("%s/builds/%s/artifacts/%s", buildTarget, b.Version, bucketName)
	stageReq := &moblabpb.StageBuildRequest{
		Name: artifactName,
	}

	c, err := moblab.NewBuildClient(ctx)
	if err != nil {
		return "", err
	}
	_, err = c.StageBuild(ctx, stageReq)
	if err != nil {
		return "", err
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

	common.Infof("Artifacts staged to %s", path.Join(bucketName, destPath))
	return destPath, nil
}
*/
