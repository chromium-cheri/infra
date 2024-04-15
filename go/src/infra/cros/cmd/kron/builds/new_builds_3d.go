// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package builds handles collecting all pubsub messages to determine readiness
// and execution of 3d configs
package builds

import (
	"context"
	"sync"

	cloudPubsub "cloud.google.com/go/pubsub"

	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	kronpb "go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"
	suschpb "go.chromium.org/chromiumos/infra/proto/go/testplans"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	"infra/cros/cmd/kron/common"
	"infra/cros/cmd/kron/pubsub"
	"infra/cros/cmd/kron/totmanager"
)

// Builds3d is the struct for processing 3d configs
type Builds3d struct {
	buildPackagesMap map[int64]*BuildPackage3d
	psClient         pubsub.ReceiveClient
	mutex            sync.Mutex
	projectID        string
	subscription     string
	bbClient         buildbucketpb.BuildsClient
	receive          bool
}

// BuildPackage3d represents a struct responsible for managing pubsub messages
// and later building CTP requests for 3D configurations.
type BuildPackage3d struct {
	Branch   suschpb.Branch
	Builds   []*kronpb.Build
	Messages []*cloudPubsub.Message
}

// EventWrapper3d encapsulates all ctp for one config per branch and associates a single metric event
type EventWrapper3d struct {
	Event       *kronpb.Event
	CtpRequests []*requestpb.Request
}

// Process3d creates a new instance of Builds3d struct
func Process3d(projectID string, subscription string, bbClient buildbucketpb.BuildsClient) (*Builds3d, error) {
	return &Builds3d{
		psClient:         nil,
		buildPackagesMap: make(map[int64]*BuildPackage3d),
		projectID:        projectID,
		subscription:     subscription,
		bbClient:         bbClient,
		receive:          true,
	}, nil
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

	if build == nil || int(build.GetStatus())&int(buildbucketpb.Status_ENDED_MASK) == 0 {
		return false
	}
	return true
}

// processBuildPackagesMap removes parent build Id entry from build package map if parent build is incomplete and nacks all associated
// pubsub messages. It also identifies the branch for completed parent release builds and updates the build package.
func processBuildPackagesMap(buildPackagesMap map[int64]*BuildPackage3d, bbClient buildbucketpb.BuildsClient) {
	parentBuildsToRemove := []int64{}
	for parentBuildID, buildPackage3d := range buildPackagesMap {
		// Identify branch and update build package
		buildPackage3d.Branch = totmanager.IdentifyBranch(int(buildPackage3d.Builds[0].GetMilestone()))
		if !isBuildStatusComplete(parentBuildID, bbClient) || buildPackage3d.Branch == suschpb.Branch_BRANCH_UNSPECIFIED {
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
		delete(buildPackagesMap, parentBuildID)
	}

	for _, buildPackage3d := range buildPackagesMap {
		for _, msg := range buildPackage3d.Messages {
			msg.Ack()
		}
	}

}

// addToBuildPackagesMap appends kron build and pubsub messages to buildPackage3d based on parent build Id
func (p *Builds3d) addToBuildPackagesMap(parentBuildID int64, kronBuild *kronpb.Build, msg *cloudPubsub.Message) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if _, ok := p.buildPackagesMap[parentBuildID]; !ok {
		// Key doesn't exist, create a new BuildPackage3d and add to the lists.
		p.buildPackagesMap[parentBuildID] = &BuildPackage3d{
			Builds:   []*kronpb.Build{},
			Messages: []*cloudPubsub.Message{},
		}
	}
	p.buildPackagesMap[parentBuildID].Builds = append(p.buildPackagesMap[parentBuildID].Builds, kronBuild)
	p.buildPackagesMap[parentBuildID].Messages = append(p.buildPackagesMap[parentBuildID].Messages, msg)
}

// ProcessMessage stores each messages in a map. It does not ack/Nack messages. It's acked accordingly in finalize.
// NOTE: If messages are not acked in "finalize", receiver client will be blocking even if context is cancelled.
func (p *Builds3d) processMessage(msg *cloudPubsub.Message) error {
	// reached timeout and should not process any pubsub message at this point
	if !p.receive {
		msg.Nack()
		return nil
	}
	kronBuild, parent, err := validateAndGenerateKronBuild(msg)
	if err != nil {
		return err
	}
	if kronBuild == nil {
		return nil
	}

	// Store the kron build and pubsub message in map with key as parent release build id
	// Note: the messages will acked or nacked based on parent build completion.
	p.addToBuildPackagesMap(parent, kronBuild, msg)

	return nil
}

func (p *Builds3d) finalize() {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// setting receive to false so that if any new pubsub message is received at this point should not be processed and just nacked.
	p.receive = false

	processBuildPackagesMap(p.buildPackagesMap, p.bbClient)
}

// GenerateBuildPackagesMapFromPubSub generates a map of builds grouped by parent build ID.
// It utilizes a finalize method to process the map by removing incomplete parent build ID entries
// and acknowledging or rejecting messages.
func (p *Builds3d) GenerateBuildPackagesMapFromPubSub() (map[int64]*BuildPackage3d, error) {
	common.Stdout.Println("Initializing Pub/Sub Receive Client")
	ctx := context.Background()
	psClient, err := pubsub.InitReceiveClientWithTimer(ctx, p.projectID, p.subscription, p.processMessage)
	if err != nil {
		common.Stdout.Println("error initializing pubsub receive client")
		return nil, err
	}

	common.Stdout.Println("Pulling messages from Pub/Sub Queue")
	err = psClient.PullAllMessagesForProcessing(p.finalize)
	if err != nil {
		return nil, err
	}
	return p.buildPackagesMap, nil
}
