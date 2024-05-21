// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package run holds all of the internal logic for the execution steps of a
// SuiteScheduler run.
package run

import (
	"context"
	"fmt"

	cloudPubsub "cloud.google.com/go/pubsub"
	kronpb "go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"
	suschpb "go.chromium.org/chromiumos/infra/proto/go/testplans"
	bb "go.chromium.org/luci/buildbucket/proto"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/luci/auth/client/authcli"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/kron/builds"
	"infra/cros/cmd/kron/common"
	"infra/cros/cmd/kron/configparser"
	"infra/cros/cmd/kron/totmanager"
)

// buildBucketHost is the URL host for the BuildBucket API.
const buildBucketHost = "cr-buildbucket.appspot.com"

// CrOSNewBuild3dCommand implements NewBuildCommand.
type CrOSNewBuild3dCommand struct {
	authOpts *authcli.Flags
	isProd   bool
	isTest   bool
	dryRun   bool

	labConfigs            *configparser.LabConfigs
	suiteSchedulerConfigs *configparser.SuiteSchedulerConfigs

	projectID string

	// Used to store builds made in the finalize step to reduce duplicate
	// generation.
	buildPackagesMap map[int64]*BuildPackage3d
	bbClient         bb.BuildsClient
}

// NewBBClient returns a bb client
func NewBBClient(authOpts *authcli.Flags) (bb.BuildsClient, error) {
	httpClient, err := cmdlib.NewHTTPClient(context.Background(), authOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create BuildBucket client: %w", err)
	}
	pClient := &prpc.Client{
		C:    httpClient,
		Host: buildBucketHost,
	}
	return bb.NewBuildsPRPCClient(pClient), nil
}

// InitCrOSNewBuild3dCommand generates and returns a CrOS NEW_BUILD 3D client which
// implements the DDDCommand interface. This client does not handle
// firmware, Android, nor multi-DUT configs.
func InitCrOSNewBuild3dCommand(authOpts *authcli.Flags, isProd, dryRun, isTest bool, labConfigs *configparser.LabConfigs, suiteSchedulerConfigs *configparser.SuiteSchedulerConfigs, projectID string) DDDCommand {
	bbClient, err := NewBBClient(authOpts)
	if err != nil {
		common.Stdout.Printf("Failed to initialize BuildBucket client: %v", err)
	}
	return &CrOSNewBuild3dCommand{
		authOpts:              authOpts,
		isProd:                isProd,
		dryRun:                dryRun,
		isTest:                isTest,
		labConfigs:            labConfigs,
		suiteSchedulerConfigs: suiteSchedulerConfigs,
		projectID:             projectID,
		buildPackagesMap:      make(map[int64]*BuildPackage3d),
		bbClient:              bbClient,
	}
}

// BuildPackage3d represents a struct responsible for managing pubsub messages
// and later building CTP requests for 3D configurations.
type BuildPackage3d struct {
	Branch   suschpb.Branch
	Builds   []*kronpb.Build
	Messages []*cloudPubsub.Message
}

// IsBuildStatusComplete checks if a given buildID is completed
func isBuildStatusComplete(buildID int64, bbClient buildbucketpb.BuildsClient) bool {
	ctx := context.Background()
	statusReq := &buildbucketpb.GetBuildStatusRequest{
		Id: buildID,
	}
	build, err := bbClient.GetBuildStatus(ctx, statusReq)
	if err != nil {
		common.Stdout.Printf("Failed to fetch build status for parent build id :%d", buildID)
		return false
	}
	fmt.Printf("Status for go/bbid/%d is %s\n", buildID, build.GetStatus())
	if build == nil || int(build.GetStatus())&int(buildbucketpb.Status_ENDED_MASK) == 0 {
		return false
	}
	return true
}

// addToBuildPackagesMap appends kron build and pubsub messages to buildPackage3d based on parent build Id
func (c *CrOSNewBuild3dCommand) addToBuildPackagesMap(kronBuild *kronpb.Build, msg *cloudPubsub.Message) {

	parentBuildID := kronBuild.GetReleaseOrchBbid()
	if _, ok := c.buildPackagesMap[parentBuildID]; !ok {
		// Key doesn't exist, create a new BuildPackage3d and add to the lists.
		c.buildPackagesMap[parentBuildID] = &BuildPackage3d{
			Builds:   []*kronpb.Build{},
			Messages: []*cloudPubsub.Message{},
		}
	}
	c.buildPackagesMap[parentBuildID].Builds = append(c.buildPackagesMap[parentBuildID].Builds, kronBuild)
	c.buildPackagesMap[parentBuildID].Messages = append(c.buildPackagesMap[parentBuildID].Messages, msg)
}

// processBuildPackagesMap removes parent build Id entry from build package map if parent build is incomplete and nacks all associated
// pubsub messages. It also identifies the branch for completed parent release builds and updates the build package.
func (c *CrOSNewBuild3dCommand) processBuildPackagesMap(buildReports *[]*builds.BuildReportPackage) error {

	for _, buildReport := range *buildReports {
		kronBuild, err := builds.TransformReportToKronBuild(buildReport.Report)
		if err != nil {
			return err
		}
		c.addToBuildPackagesMap(kronBuild, buildReport.Message)
	}

	parentBuildsToRemove := []int64{}
	for parentBuildID, buildPackage3d := range c.buildPackagesMap {
		// Identify branch and update build package
		branch, err := totmanager.IdentifyBranch(int(buildPackage3d.Builds[0].GetMilestone()))
		if err != nil {
			return err
		}
		buildPackage3d.Branch = branch
		if !isBuildStatusComplete(parentBuildID, c.bbClient) || buildPackage3d.Branch == suschpb.Branch_BRANCH_UNSPECIFIED {
			common.Stdout.Printf("Release Orchestrator R%d-%s go/bbid/%d identified as %s branch is removed because it is still actively running. Has %d completed builds so far\n", buildPackage3d.Builds[0].Milestone, buildPackage3d.Builds[0].Version, parentBuildID, buildPackage3d.Branch, len(buildPackage3d.Builds))
			// Nack build messages for incomplete status parent builds
			for _, msg := range buildPackage3d.Messages {
				msg.Nack()
			}
			parentBuildsToRemove = append(parentBuildsToRemove, parentBuildID)
		} else {
			// Ack build messages for complete status parent builds
			for _, msg := range buildPackage3d.Messages {
				// TODO(b/334117687):while the features are being rolled out do not want the message to disappear.
				msg.Nack()
			}
		}
	}
	// Remove parent BBIDs which are still actively running.
	for _, parentBuildID := range parentBuildsToRemove {
		delete(c.buildPackagesMap, parentBuildID)
	}

	for _, buildPackage3d := range c.buildPackagesMap {
		for _, msg := range buildPackage3d.Messages {
			msg.Ack()
		}
	}
	return nil
}

// Name returns the custom name of the command. This will be used in logging.
func (c *CrOSNewBuild3dCommand) Name() string {
	return "CrOSNewBuilds3d"
}

// FetchBuilds retrieves all builds currently sitting in the release team's
// completed build Pub/Sub queue.
func (c *CrOSNewBuild3dCommand) FetchBuilds() error {
	// Fetch BuildReports from the Release Pub/Sub firehose.
	common.Stdout.Println("Fetching builds from Pub/Sub.")

	// If we are in test mode then pull from the testing Pub/Sub subscription
	// where we do not ACK messages.
	subscriptionID := common.BuildsSubscription3dTesting

	// NOTE: We are ignoring the response from this function because our helper
	// function gives us the list of Kron builds as a struct field.
	_, err := builds.IngestBuildsFromPubSub(c.projectID, subscriptionID, c.isProd, c.processBuildPackagesMap)
	if err != nil {
		return err

	}
	for parentBuildID, buildPackage3d := range c.buildPackagesMap {
		common.Stdout.Printf("Release Orchestrator R%d-%s go/bbid/%d identified as %s branch. Has %d completed builds so far\n", buildPackage3d.Builds[0].Milestone, buildPackage3d.Builds[0].Version, parentBuildID, buildPackage3d.Branch, len(buildPackage3d.Builds))
	}
	return nil
}

// FetchTriggeredConfigs takes in a list of kron builds and finds which
// SuiteScheduler Configs they trigger. This is then organized into a map to be
// used by the next stage in the pipeline.
func (c *CrOSNewBuild3dCommand) FetchTriggeredConfigs() error {
	return nil
}

// ScheduleRequests generates CTP Requests, batches them into BuildBucket
// requests, and Schedules them via the BuildBucket API.
func (c *CrOSNewBuild3dCommand) ScheduleRequests() error {
	return nil
}
