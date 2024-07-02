// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"context"
	"fmt"

	kronpb "go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"
	suschpb "go.chromium.org/chromiumos/infra/proto/go/testplans"
	"go.chromium.org/luci/auth/client/authcli"

	"infra/cros/cmd/kron/builds"
	"infra/cros/cmd/kron/common"
	"infra/cros/cmd/kron/configparser"
	"infra/cros/cmd/kron/metrics"
	"infra/cros/cmd/kron/pubsub"
)

// CrOSMultiDUTCommand implements NewBuildCommand.
type CrOSMultiDUTCommand struct {
	authOpts *authcli.Flags
	isProd   bool
	isTest   bool
	dryRun   bool

	labConfigs            *configparser.LabConfigs
	suiteSchedulerConfigs *configparser.SuiteSchedulerConfigs

	projectID string
}

// InitCrOSMultiDUTCommand generates and returns a CrOS MULTI_DUT client which
// implements the NewBuildCommand interface. This client will only handle
// MULTI_DUT configs.
func InitCrOSMultiDUTCommand(authOpts *authcli.Flags, isProd, dryRun, isTest bool, labConfigs *configparser.LabConfigs, suiteSchedulerConfigs *configparser.SuiteSchedulerConfigs, projectID string) NewBuildCommand {
	return &CrOSMultiDUTCommand{
		authOpts:              authOpts,
		isProd:                isProd,
		dryRun:                dryRun,
		isTest:                isTest,
		labConfigs:            labConfigs,
		suiteSchedulerConfigs: suiteSchedulerConfigs,
		projectID:             projectID,
	}
}

// Name returns the custom name of the command. This will be used in logging.
func (c *CrOSMultiDUTCommand) Name() string {
	return "CrOSMultiDUT"
}

func (c *CrOSMultiDUTCommand) finalizeIngest(buildReports *[]*builds.BuildReportPackage) error {
	// Exit early if no buildReports were received from the Pub/Sub queue. This
	// is not an error, it just means that all builds have completed for the day
	// or are in flight.
	if len(*buildReports) == 0 {
		return nil
	}

	for _, report := range *buildReports {
		// If we are testing then do not Ack the message as we want to store
		// messages in this queue for rapid testing.
		if c.isTest {
			report.Message.Nack()
		} else {
			report.Message.Nack()
		}
	}

	return nil
}

// FetchBuilds gathers builds out of the Release Pub/Sub stream and converts
// them to kronpb.Builds.
func (c *CrOSMultiDUTCommand) FetchBuilds() ([]*kronpb.Build, error) {
	// Fetch BuildReports from the Release Pub/Sub firehose.
	common.Stdout.Println("Fetching builds from Pub/Sub.")

	// If we are in test mode then pull from the testing Pub/Sub subscription
	// where we do not ACK messages.
	subscriptionID := common.BuildsSubscription
	if c.isTest {
		subscriptionID = common.BuildsSubscriptionTesting
	}

	// NOTE: We are ignoring the response from this function because our helper
	// function gives us the list of Kron builds as a struct field.
	buildReports, err := builds.IngestBuildsFromPubSub(c.projectID, subscriptionID, c.isProd, c.finalizeIngest)
	if err != nil {
		return nil, err
	}

	// Transform the release BuildReports into Kron usable kronpb.Build.
	kronBuilds := []*kronpb.Build{}
	for _, report := range buildReports {
		kronBuild, err := builds.TransformReportToKronBuild(report.Report)
		if err != nil {
			return nil, err
		}

		kronBuilds = append(kronBuilds, kronBuild)
	}

	return kronBuilds, nil
}

func (c *CrOSMultiDUTCommand) FetchTriggeredConfigs(kronBuilds []*kronpb.Build) (map[*kronpb.Build][]*suschpb.SchedulerConfig, error) {
	return fetchTriggeredConfigs(kronBuilds, c.suiteSchedulerConfigs, c.suiteSchedulerConfigs.FetchMultiDUTConfigsByBuildTarget)
}

// TODO: rename or remove
type multiDUTTargetPair struct {
	config             *suschpb.SchedulerConfig
	primary            *kronpb.Build
	secondary          *kronpb.Build
	secondaryIsAndroid bool
}

func convertFunc(pre map[builds.RequiredBuild][]*multiDUTTargetPair) map[builds.RequiredBuild][]*suschpb.SchedulerConfig {
	convertedMap := map[builds.RequiredBuild][]*suschpb.SchedulerConfig{}

	for requiredBuild, packages := range pre {
		convertedMap[requiredBuild] = []*suschpb.SchedulerConfig{}

		for _, wrapper := range packages {
			convertedMap[requiredBuild] = append(convertedMap[requiredBuild], wrapper.config)
		}
	}

	return convertedMap
}

func confirmKronBuildListAndMapMatch(convertedMap map[builds.RequiredBuild][]*suschpb.SchedulerConfig, fetchedSecondaryTargets []*kronpb.Build) error {
	for _, target := range fetchedSecondaryTargets {
		reqBuild := builds.RequiredBuild{
			BuildTarget: target.GetBuildTarget(),
			Board:       target.GetBoard(),
			Milestone:   int(target.GetMilestone()),
		}

		if _, ok := convertedMap[reqBuild]; !ok {
			return fmt.Errorf("build for buildTarget %s for board %s on milestone %d not in the request map", target.GetBuildTarget(), target.GetBoard(), target.GetMilestone())
		}
	}

	return nil
}

func recombineMap(secondaryTargetsRequestMap map[builds.RequiredBuild][]*multiDUTTargetPair, fetchedSecondaryTargets []*kronpb.Build) (map[builds.RequiredBuild][]*multiDUTTargetPair, error) {
	// Fill the the return map only with targets that were successfully fetched
	// from LTS.
	for _, build := range fetchedSecondaryTargets {
		reqBuild := builds.RequiredBuild{
			BuildTarget: build.GetBuildTarget(),
			Board:       build.GetBoard(),
			Milestone:   int(build.GetMilestone()),
		}

		if _, ok := secondaryTargetsRequestMap[reqBuild]; !ok {
			return nil, fmt.Errorf("long-term storage fetched secondary target not in originally requested map")
		}

		// Populate the secondary target field with the fetched Kron Build.
		for _, targetPairs := range secondaryTargetsRequestMap[reqBuild] {
			targetPairs.secondary = build
		}
	}

	return secondaryTargetsRequestMap, nil
}

func addRequestsToMap(secondaryTargetsRequestMap map[builds.RequiredBuild][]*multiDUTTargetPair, requests map[*suschpb.SchedulerConfig][]*multiDUTTargetPair) (map[*suschpb.SchedulerConfig][]*multiDUTTargetPair, error) {
	for build, targetPairs := range secondaryTargetsRequestMap {
		if len(targetPairs) == 0 {
			return nil, fmt.Errorf("no target pairs for board %s buildTarget %s milestone %d", build.Board, build.BuildTarget, build.Milestone)
		}

		for _, pair := range targetPairs {
			if _, ok := requests[pair.config]; !ok {
				requests[pair.config] = []*multiDUTTargetPair{}
			}

			requests[pair.config] = append(requests[pair.config], pair)
		}

	}

	return requests, nil
}

func (c *CrOSMultiDUTCommand) ScheduleRequests(kronBuildMap map[*kronpb.Build][]*suschpb.SchedulerConfig) error {
	androidTargets := []*kronpb.Build{}
	requests := map[*suschpb.SchedulerConfig][]*multiDUTTargetPair{}

	secondaryTargetsRequestMap := map[builds.RequiredBuild][]*multiDUTTargetPair{}
	secondaryTargetRequests := []*builds.RequiredBuild{}

	// Gather requests for all secondary targets.
	// TODO: function out
	for build, configs := range kronBuildMap {
		for _, config := range configs {
			// Gather the target pairs for the defined config
			targets, err := c.suiteSchedulerConfigs.FetchMultiDUTConfigTargetOptionsForBoard(config.Name, build.BuildTarget)
			if err != nil {
				return err
			}

			// Generate a build image request for the secondary targets.
			//
			// NOTE: If the secondary target is an android board then we will
			// not be fetching from the long term storage build database.
			for _, target := range targets.Secondaries {
				// If the secondary target is an android device build the
				// kronpb.Build now with the static pinned information stored in
				// the config.
				// TODO: function out
				if target.IsAndroid {
					if _, ok := requests[config]; !ok {
						requests[config] = []*multiDUTTargetPair{}
					}

					// TODO: verify if the buildTarget is all we need for the
					// android hash.
					androidBuildUUID, err := builds.GenerateAndroidBuildUUIDHash(target.BuildTarget, "", "")
					if err != nil {
						return err
					}

					androidTarget := &kronpb.Build{
						BuildUuid:   androidBuildUUID,
						RunUuid:     metrics.GetRunID(),
						CreateTime:  common.TimestamppbNowWithoutNanos(),
						BuildTarget: target.BuildTarget,
						Version:     config.AndroidImageVersion,
						Board:       target.Board,
					}

					requests[config] = append(requests[config], &multiDUTTargetPair{
						config:             config,
						primary:            build,
						secondary:          androidTarget,
						secondaryIsAndroid: true,
					})

					// TODO: upload this build to the metrics pipeline so that
					// we can fetch for it later in the debug dashboard. We may
					// also want to send it to LTS.
					androidTargets = append(androidTargets, androidTarget)

					// Skip the rest of the loop since we do not need to fetch
					// the android build from LTS.
					continue
				}

				requestedSecondaryTarget := builds.RequiredBuild{
					BuildTarget: target.BuildTarget,
					Board:       target.Board,
					// NOTE: This will not work when the primary target is and
					// Android device. This is not supported right now so it is
					// not a blocker.
					Milestone: int(build.GetMilestone()),
				}

				// Add key to the map and target to the list if this is the
				// first time it has appeared.
				if _, ok := secondaryTargetsRequestMap[requestedSecondaryTarget]; !ok {
					secondaryTargetsRequestMap[requestedSecondaryTarget] = []*multiDUTTargetPair{}
					secondaryTargetRequests = append(secondaryTargetRequests, &requestedSecondaryTarget)
				}

				secondaryTargetsRequestMap[requestedSecondaryTarget] = append(secondaryTargetsRequestMap[requestedSecondaryTarget], &multiDUTTargetPair{
					config:  config,
					primary: build,
					// NOTE: This will be populated when we fetch from LTS.
					secondary:          nil,
					secondaryIsAndroid: false,
				})
			}

		}
	}

	// Send all android targets to the metrics pipeline.
	ctx := context.Background()
	psClient, sqlClient, err := createBuildsPublishingClients(ctx, c.projectID, c.isProd)
	if err != nil {
		return err
	}

	if !c.isTest {
		common.Stdout.Println("Logging android targets to LTS and the metrics pipeline")
		for _, androidTarget := range androidTargets {
			err = publishBuild(ctx, androidTarget, psClient, sqlClient)
			if err != nil {
				return err
			}
		}
	}

	// Fetch secondary images.
	fetchedSecondaryTargets, err := fetchRequiredBuildsFromLTS(ctx, secondaryTargetRequests, c.isProd)
	if err != nil {
		return err
	}

	convertedMap := convertFunc(secondaryTargetsRequestMap)

	common.Stdout.Printf("Initializing client for pub sub topic %s", common.EventsPubSubTopic)
	eventPublishClient, err := pubsub.InitPublishClient(ctx, c.projectID, common.EventsPubSubTopic)
	if err != nil {
		return err
	}
	// Check for missing targets
	convertedMap, err = logMissingBuilds(convertedMap, c.suiteSchedulerConfigs, eventPublishClient, secondaryTargetRequests, fetchedSecondaryTargets, c.isTest)
	if err != nil {
		return err
	}

	err = confirmKronBuildListAndMapMatch(convertedMap, fetchedSecondaryTargets)
	if err != nil {
		return err
	}

	// After we have logged the missing builds reconvert the map back so that we
	// can fill in the remaining target pairs.
	secondaryTargetsRequestMap, err = recombineMap(secondaryTargetsRequestMap, fetchedSecondaryTargets)
	if err != nil {
		return err
	}

	requests, err = addRequestsToMap(secondaryTargetsRequestMap, requests)
	if err != nil {
		return err
	}

	// Build CTP Requests with the secondary image attached

	// do the rest of scheduleRequests()
	return nil
}
