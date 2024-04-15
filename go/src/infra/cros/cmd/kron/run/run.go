// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package run holds all of the internal logic for the execution steps of a
// SuiteScheduler run.
package run

import (
	"sync"
	"time"

	"go.chromium.org/luci/auth/client/authcli"

	"infra/cros/cmd/kron/buildbucket"
	"infra/cros/cmd/kron/builds"
	"infra/cros/cmd/kron/common"
	"infra/cros/cmd/kron/configparser"
	"infra/cros/cmd/kron/ctprequest"
)

// TimedEvents fetches all configs which are are triggered at the current
// day:hour, fetches all relevant build images, and then schedules their
// subsequent CTP requests via BuildBucket.
// TODO(b/315340446 | b/319463660): This function cannot be completed till we have some sort
// of long term storage to fetch build image information from.
func TimedEvents() error {
	suiteSchedulerConfigs, err := fetchSuschConfigs()
	if err != nil {
		return err

	}
	// Format time as KronTime for searching through the configs.
	// TODO(b/319463660): implement option for passed in time, similar to the
	// -start-time flag in the search CLI command.
	operatingTime := common.TimeToKronTime(time.Now())

	// Fetch all configs, from all TIMED_EVENT types, which are triggered at the
	// current operating time.
	timedEvents, err := fetchTimedEvents(operatingTime, suiteSchedulerConfigs)
	if err != nil {
		return err
	}

	// TODO(b/319463660): Calculate all images needed for triggered TIME_EVENT
	// configs.

	// TODO(b/315340446): Fetch the newest build image for each target option.

	// Build CTP requests
	ctpRequests := ctprequest.CTPRequests{}
	for _, event := range timedEvents {
		// TODO(b/315340446 | b/319463660): Once long term storage of build images is in place then
		// we can properly build CTP requests. Right now we are not passing in
		// target options nor build images.
		ctpRequests = append(ctpRequests, ctprequest.BuildAllCTPRequests(event, configparser.TargetOptions{})...)
	}

	// TODO(b/319463660): Schedule each CTP request via BB API.

	return nil
}

// NewBuilds fetches all builds from the release Pub/Sub queue, finds all
// triggered NEW_BUILD configs, then builds their respective CTP requests for
// BB.
func NewBuilds(authOpts *authcli.Flags, isProd, dryRun bool) error {
	suiteSchedulerConfigs, err := fetchSuschConfigs()
	if err != nil {
		return err

	}
	projectID := fetchProjectID(isProd)
	// Get build information
	// TODO(b/315340446): Inside this client we need to not ACK the builds until
	// we can launch the BB task. This may require that we do a lot of heavy
	// lifting in the callback but overall it would be safer.
	common.Stdout.Println("Fetching builds from Pub/Sub.")
	releaseBuilds, err := builds.IngestBuildsFromPubSub(projectID, common.BuildsSubscription, isProd)
	if err != nil {
		return err

	}

	// Build the list of all configs triggered by the ingested build images.
	common.Stdout.Println("Gathering all configs triggered from retrieved build images.")
	err = fetchTriggeredNewBuildConfigs(releaseBuilds, suiteSchedulerConfigs)
	if err != nil {
		return err
	}

	common.Stdout.Println("Filtering out SuSch configs not on migration allowlist.")
	releaseBuilds = filterConfigs(releaseBuilds)

	// Build CTP Requests for all triggered configs.
	err = buildCTPRequests(releaseBuilds, suiteSchedulerConfigs)
	if err != nil {
		return err
	}

	if len(releaseBuilds) == 0 {
		common.Stderr.Println("No builds found")
		return nil
	}

	// CTP is bottlenecked by it's drone count. To combat this, combine tests
	// requests into one large CTP request.
	ctpRequests := combineCTPRequests(releaseBuilds)

	// If staging reduce requests to 5 MAX.
	if !isProd {
		ctpRequests = limitStagingRequests(ctpRequests)
	}

	schedulerClient, publishClient, err := initializeScheduleAndPublisClient(authOpts, projectID, isProd, dryRun)
	if err != nil {
		return err
	}

	// Introduce a wait group to hold for all spun out goroutines.
	var wg sync.WaitGroup

	// Schedule all requests via BuildBucket in parallel.
	for configName, requestList := range ctpRequests {
		wg.Add(1)
		go scheduleBatchViaBB(requestList, configName, schedulerClient, publishClient, &wg)
	}

	common.Stdout.Println("Waiting for batched requests to finish scheduling...")
	wg.Wait()
	common.Stdout.Println("NEW_BUILD scheduling completed")

	return nil
}

// NewBuilds3d fetches all builds from the release Pub/Sub queue, checks
// if all builds have completed, then builds CTP request for all 3d configs and executes them.
func NewBuilds3d(authOpts *authcli.Flags, isProd, dryRun bool) error {
	suiteSchedulerConfigs, err := fetchSuschConfigs()
	if err != nil {
		return err

	}
	projectID := fetchProjectID(isProd)

	bbClient, err := buildbucket.NewBBClient(authOpts)
	if err != nil {
		return err
	}
	process3d, err := builds.Process3d(projectID, common.BuildsSubscription3d, bbClient)
	if err != nil {
		common.Stdout.Println("Error occurred while initializing newBuilds3d")
		return err
	}
	buildPackagesMap, err := process3d.GenerateBuildPackagesMapFromPubSub()
	if err != nil {
		common.Stdout.Println("Error occurred while generating build packages map from pubsub")
		return err
	}

	// log number of kron builds, milestone & version for each parent release build
	common.Stdout.Printf("Completed release builds for building 3d configs\n")
	for parentBuildID, buildPackage3d := range buildPackagesMap {
		common.Stdout.Printf("Release Orchestrator R%d-%s go/bbid/%d identified as %s branch. Has %d completed builds.\n", buildPackage3d.Builds[0].Milestone, buildPackage3d.Builds[0].Version, parentBuildID, buildPackage3d.Branch, len(buildPackage3d.Builds))
	}

	all3dConfigs := suiteSchedulerConfigs.FetchAllNewBuild3dConfigs()
	common.Stdout.Printf("Length of configlist is %d\n", len(all3dConfigs))

	all3dEventWrapper, err := buildCTPRequestsFor3dConfigs(buildPackagesMap, all3dConfigs)
	if err != nil {
		common.Stdout.Println("Error occurred while building ctp requests/event wrappers")
		return err
	}

	if len(all3dEventWrapper) == 0 {
		common.Stderr.Println("No builds found")
		return nil
	}

	// If staging reduce requests to 1 MAX
	if !isProd {
		all3dEventWrapper = limit3dStagingRequests(all3dEventWrapper)
	}

	schedulerClient, publishClient, err := initializeScheduleAndPublisClient(authOpts, projectID, isProd, dryRun)
	if err != nil {
		return err
	}

	// Introduce a wait group to hold for all spun out goroutines.
	var wg sync.WaitGroup

	// Schedule all requests via BuildBucket in parallel. Processes one config one branch in one batch.
	for _, eventWrapper3d := range all3dEventWrapper {
		wg.Add(1)
		go sendBatch3d(schedulerClient, publishClient, &wg, eventWrapper3d)
	}

	common.Stdout.Println("Waiting for batched requests to finish scheduling...")
	wg.Wait()
	common.Stdout.Println("NEW_BUILD_3D scheduling completed")

	return nil
}
