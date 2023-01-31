// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"context"
	"fmt"
	"os"
	"path"
	"strconv"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/platform/dev-util/src/chromiumos/ctp/builder"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/option"
	moblabpb "google.golang.org/genproto/googleapis/chromeos/moblab/v1beta1"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/pkg/google.golang.org/google/chromeos/moblab"
	"infra/cros/cmd/satlab/internal/site"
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

// runSuite holds the arguments that are needed for the run suite command.
type runSuite struct {
	runSuiteFlags
}

// Run attempts to run a suite and returns an exit status.
func (c *runSuite) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the run command.
func (c *runSuite) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {
	ctx := context.Background()

	var tp *test_platform.Request_TestPlan
	tp = builder.TestPlanForSuites([]string{c.suite})

	// fetch droneId of local Satlab box and construct Dimensions
	drone, err := commands.GetDockerHostBoxIdentifier()
	if err != nil {
		return errors.Annotate(err, "satlab get docker host box identifier").Err()
	}
	drone = fmt.Sprintf("satlab-%s", drone)
	dims := map[string]string{"drone": drone}

	image := fmt.Sprintf("%s-release/R%s-%s", c.board, c.milestone, c.build)

	builderId := &buildbucketpb.BuilderID{
		Project: os.Getenv("LUCI_PROJECT"),
		Bucket:  os.Getenv("CTP_BUILDER_BUCKET"),
		Builder: os.Getenv("CTP_BUILDER"),
	}

	bbClient := &bbClientImpl{client: builder.CTPBuilder{
		Image:       image,
		Board:       c.board,
		Model:       c.model,
		Pool:        "xolabs-satlab",
		CFT:         true,
		TestPlan:    tp,
		BuilderID:   builderId,
		Dimensions:  dims,
		ImageBucket: os.Getenv("GCS_BUCKET"),
		AuthOptions: &site.DefaultAuthOptions,
	}}

	client, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile("/home/satlab/keys/service_account_s4p.json"))
	if err != nil {
		return errors.Annotate(err, "satlab new moblab api build client").Err()
	}
	moblabClient := &moblabClientImpl{client: client}

	c.innerRunWithClients(ctx, moblabClient, bbClient)
	return nil
}

func (c *runSuite) innerRunWithClients(ctx context.Context, moblabClient MoblabClient, bbClient BuildbucketClient) error {
	_, err := c.StageImageToBucket(ctx, moblabClient)
	if err != nil {
		return errors.Annotate(err, "satlab stage image to bucket").Err()
	}
	_, err = ScheduleBuild(ctx, bbClient)
	if err != nil {
		return errors.Annotate(err, "satlab schedule build").Err()
	}
	return nil
}

func (c *runSuite) StageImageToBucket(ctx context.Context, moblabClient MoblabClient) (string, error) {
	fmt.Println("stage to bucket...")

	bucket := os.Getenv("GCS_BUCKET")
	if bucket == "" {
		fmt.Println("GCS_BUCKET not found")
		return "", nil
	}

	buildTarget := buildTargetParent(c.board, c.model)
	artifactName := fmt.Sprintf("%s/builds/%s/artifacts/%s", buildTarget, c.build, os.Getenv("GCS_BUCKET"))
	stageReq := &moblabpb.StageBuildRequest{
		Name: artifactName,
	}

	_, err := moblabClient.StageBuild(ctx, stageReq)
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
		stageStatus, err = moblabClient.CheckBuildStageStatus(ctx, req)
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

	fmt.Printf("\nArtifacts staged to %s\n", path.Join(os.Getenv("GCS_BUCKET"), destPath))
	return destPath, nil
}

func ScheduleBuild(ctx context.Context, bbClient BuildbucketClient) (string, error) {
	fmt.Println("schedule build...")

	ctpBuild, err := bbClient.ScheduleCTPBuild(ctx)
	if err != nil {
		return "", err
	}
	fmt.Printf("\n-- BUILD LINK --\nhttps://ci.chromium.org/ui/b/%s\n\n", strconv.Itoa(int(ctpBuild.Id)))
	return "", nil
}

func buildTargetParent(board string, model string) string {
	artifactName := fmt.Sprintf("buildTargets/%s/models/%s", board, model)
	return artifactName
}

// BuildbucketClient interface provides subset of Buildbucket methods relevant to Satlab CLI
type BuildbucketClient interface {
	ScheduleCTPBuild(ctx context.Context) (*buildbucketpb.Build, error)
}

type bbClientImpl struct {
	client builder.CTPBuilder
}

func (c *bbClientImpl) ScheduleCTPBuild(ctx context.Context) (*buildbucketpb.Build, error) {
	return c.client.ScheduleCTPBuild(ctx)
}

// MoblabClient interface provides subset of Moblab API methods relevant to Satlab CLI
type MoblabClient interface {
	StageBuild(ctx context.Context, req *moblabpb.StageBuildRequest) (*moblab.StageBuildOperation, error)
	CheckBuildStageStatus(ctx context.Context, req *moblabpb.CheckBuildStageStatusRequest) (*moblabpb.CheckBuildStageStatusResponse, error)
}

type moblabClientImpl struct {
	client *moblab.BuildClient
}

func (c *moblabClientImpl) StageBuild(ctx context.Context, req *moblabpb.StageBuildRequest) (*moblab.StageBuildOperation, error) {
	return c.client.StageBuild(ctx, req)
}

func (c *moblabClientImpl) CheckBuildStageStatus(ctx context.Context, req *moblabpb.CheckBuildStageStatusRequest) (*moblabpb.CheckBuildStageStatusResponse, error) {
	return c.client.CheckBuildStageStatus(ctx, req)
}
