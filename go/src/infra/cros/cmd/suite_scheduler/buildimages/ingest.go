// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// buildimages fetches and handles the build image information from the release
// team.
package buildimages

import (
	"context"
	"fmt"
	"infra/cros/cmd/suite_scheduler/metrics"
	"infra/cros/cmd/suite_scheduler/pubsub"
	"strconv"
	"strings"

	cloudPubsub "cloud.google.com/go/pubsub"
	"github.com/google/uuid"

	buildPB "go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	suschPB "go.chromium.org/chromiumos/infra/proto/go/test_platform/suite_scheduler/v15"
)

const projectID = "google.com:suite-scheduler-staging"
const subscriptionName = "chromeos-builds-all"

// TODO(juahurta): Build a function that reads the PS message, turns it into a
// proto msg, then tries to write it to write it to a "storage location".
func processPSMessage(msg *cloudPubsub.Message) error {

	// ***** PSEUDO-CODE Logic *****

	// Transform the data into a proto struct
	buildReport := buildPB.BuildReport{}
	err := proto.Unmarshal(msg.Data, &buildReport)
	if err != nil {
		return err
	}

	if buildReport.Type != buildPB.BuildReport_BUILD_TYPE_RELEASE || buildReport.Status.Value != buildPB.BuildReport_BuildStatus_SUCCESS {
		msg.Nack()
	}

	// for variant(variant is gonna need to be extracted from target), model
	var milestone int64
	var version string
	for _, item := range buildReport.Config.Versions {

		switch item.Kind {
		case buildPB.BuildReport_BuildConfig_VERSION_KIND_MILESTONE:
			milestone, err = strconv.ParseInt(item.Value, 10, 64)
			if err != nil {
				return err
			}
		case buildPB.BuildReport_BuildConfig_VERSION_KIND_PLATFORM:
			version = item.Value

		}
	}

	var imagePath string
	for _, item := range buildReport.Artifacts {
		switch item.Type {
		case buildPB.BuildReport_BuildArtifact_IMAGE_ZIP:
			imagePath = item.Uri.GetGcs()
		}
	}

	var board string
	var variant string

	if buildReport.Config.Target.Name == "amd64-generic" {
		board = buildReport.Config.Target.Name
	} else {
		before, after, didCut := strings.Cut(buildReport.Config.Target.Name, "-")
		board = before
		if didCut {
			variant = after
		}
	}

	models := []string{}

	for _, item := range buildReport.Config.Models {
		models = append(models, item.Name)
	}

	rows := []*suschPB.BuildInformation{}

	if len(models) > 0 {
		for _, model := range models {
			buildRow := suschPB.BuildInformation{
				BuildUid:    &suschPB.UID{Id: uuid.NewString()},
				RunUid:      &suschPB.UID{Id: metrics.GetRunID().Id},
				CreateTime:  timestamppb.Now(),
				Bbid:        buildReport.GetBuildbucketId(),
				BuildTarget: buildReport.Config.Target.Name,
				Milestone:   milestone,
				Version:     version,
				ImagePath:   imagePath,
				Board:       board,
				Variant:     variant,
				Model:       model,
			}
			rows = append(rows, &buildRow)
		}
	} else {
		buildRow := suschPB.BuildInformation{
			BuildUid:    &suschPB.UID{Id: uuid.NewString()},
			RunUid:      &suschPB.UID{Id: metrics.GetRunID().Id},
			CreateTime:  timestamppb.Now(),
			Bbid:        buildReport.GetBuildbucketId(),
			BuildTarget: buildReport.Config.Target.Name,
			Milestone:   milestone,
			Version:     version,
			ImagePath:   imagePath,
			Board:       board,
			Variant:     variant,
			Model:       board,
		}
		rows = append(rows, &buildRow)

	}

	fmt.Printf("%+v\n", rows)

	// If success, Ack(), else Nack()
	// ***** PSEUDO-CODE Logic *****

	msg.Nack()

	return nil
}

// TODO(juahurta): Return raw builds so that we can use then to trigger `NEW_BUILD` configs.
func IngestBuildsFromPubSub() ([]string, error) {

	ctx := context.Background()

	receiveClient, err := pubsub.InitReceiveClientWithTimer(ctx, projectID, subscriptionName, processPSMessage)
	if err != nil {
		return nil, err
	}

	messages, err := receiveClient.PullMessages()
	if err != nil {
		return nil, err
	}

	fmt.Printf("messages: \n%+v\n", messages)

	return nil, nil
}
