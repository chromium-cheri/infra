// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// buildimages fetches and handles the build image information from the release
// team.
package buildimages

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	cloudPubsub "cloud.google.com/go/pubsub"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	buildPB "go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	suschPB "go.chromium.org/chromiumos/infra/proto/go/test_platform/suite_scheduler/v15"

	"infra/cros/cmd/suite_scheduler/metrics"
	"infra/cros/cmd/suite_scheduler/pubsub"
)

const projectID = "google.com:suite-scheduler-staging"
const subscriptionName = "chromeos-builds-all"

func extractMilestoneAndVersion(versions []*buildPB.BuildReport_BuildConfig_Version) (int64, string, error) {
	var err error
	milestone := int64(0)
	version := ""

	// Extract milestone and platform version from the versions list.
	for _, versionInfo := range versions {
		switch versionInfo.Kind {
		case buildPB.BuildReport_BuildConfig_VERSION_KIND_MILESTONE:
			milestone, err = strconv.ParseInt(versionInfo.Value, 10, 64)
			if err != nil {
				return 0, "", err
			}
		case buildPB.BuildReport_BuildConfig_VERSION_KIND_PLATFORM:
			version = versionInfo.Value

		}
	}

	return milestone, version, nil
}

func extractImagePath(artifacts []*buildPB.BuildReport_BuildArtifact) (string, error) {
	// Fetch the GCS path to the created image.
	for _, artifact := range artifacts {
		switch artifact.Type.String() {
		case "IMAGE_ZIP":
			return artifact.Uri.GetGcs(), nil
		}
	}

	return "", fmt.Errorf("no imagePath found in artifacts")
}

// extractBoardAndVariant will extract the board and potential variant from the
// build target.
func extractBoardAndVariant(buildTarget string) (string, string, error) {
	board := ""
	variant := ""
	// amd64-generic is a unique board which has a hyphen in its board name. If
	// more boards begin to follow this pattern we may want to turn this into a
	// tracking list.
	if buildTarget == "amd64-generic" {
		board = buildTarget
	} else {
		before, after, didCut := strings.Cut(buildTarget, "-")
		board = before
		if didCut {
			variant = after
		}
	}

	if board == "" {
		return "", "", fmt.Errorf("no board provided in build target")
	}

	return board, variant, nil
}

func extractModels(reportModels []*buildPB.BuildReport_BuildConfig_Model, board string) []string {
	models := []string{}

	for _, model := range reportModels {
		models = append(models, model.Name)
	}

	// If no models were provided use the board name in it's place. This is odd
	// but it is standard convention in the area. E.g. brya-brya.
	if len(models) == 0 {
		models = append(models, board)
	}

	return models
}

func generateBuildTableRows(buildTarget, version, imagePath, board, variant string, milestone, bbid int64, models []string) []*suschPB.BuildInformation {
	createTime := timestamppb.Now()

	rows := []*suschPB.BuildInformation{}
	for _, model := range models {
		buildRow := suschPB.BuildInformation{
			BuildUid:    &suschPB.UID{Id: uuid.NewString()},
			RunUid:      &suschPB.UID{Id: metrics.GetRunID().Id},
			CreateTime:  createTime,
			Bbid:        bbid,
			BuildTarget: buildTarget,
			Milestone:   milestone,
			Version:     version,
			ImagePath:   imagePath,
			Board:       board,
			Variant:     variant,
			Model:       model,
		}
		rows = append(rows, &buildRow)
	}

	return rows
}

func transformReportToRows(report *buildPB.BuildReport) ([]*suschPB.BuildInformation, error) {

	// Validate report.config report, report.config.target,  exist

	// for variant(variant is gonna need to be extracted from target), model
	milestone, version, err := extractMilestoneAndVersion(report.Config.Versions)
	if err != nil {
		return nil, err
	}

	imagePath, err := extractImagePath(report.Artifacts)
	if err != nil {
		return nil, fmt.Errorf("%d: %s found %+v", report.GetBuildbucketId(), err, report)
	}

	board, variant, err := extractBoardAndVariant(report.Config.Target.Name)

	// Extract models in which the image can apply towards.
	models := extractModels(report.Config.Models, board)

	rows := generateBuildTableRows(report.Config.Target.Name, version, imagePath, board, variant, milestone, report.GetBuildbucketId(), models)

	return rows, nil
}

func validateReport(report *buildPB.BuildReport) error {
	reportBBID := report.GetBuildbucketId()
	if report.Config == nil {
		return fmt.Errorf("report for go/bbid/%d contains a nil config", reportBBID)
	}

	if report.Config.Target == nil {
		return fmt.Errorf("report for go/bbid/%d contains a nil build target", reportBBID)
	}

	return nil
}

func (f *Fetcher) processPSMessage(msg *cloudPubsub.Message) error {
	// Transform the data into a proto struct
	buildReport := buildPB.BuildReport{}
	err := proto.Unmarshal(msg.Data, &buildReport)
	if err != nil {
		return err
	}

	// Check for a successful release build. Ignore all types of reports.
	if buildReport.Type != buildPB.BuildReport_BUILD_TYPE_RELEASE || buildReport.Status.Value.String() != "SUCCESS" {
		// TODO(b/315340446): Switch to ACK() once we have this sending
		// information to long term storage.
		msg.Nack()
		return nil
	}
	// Ingest the report and return all rows which would be produced.
	rows, err := transformReportToRows(&buildReport)
	if err != nil {
		return err
	}

	// Store build locally for NEW_BUILD configs.
	for _, row := range rows {
		f.NewBuilds <- *row
	}
	// TODO(b/315340446): Send the rows to be stored in long term storage.
	// fmt.Printf("%+v\n", rows)

	// TODO(b/315340446): remove blanket nack-ing once we are able to store the
	// messages in long term storage.
	msg.Nack()

	return nil
}

type Fetcher struct {
	NewBuilds chan suschPB.BuildInformation
}

// IngestBuildsFromPubSub connects to pubsub ingests all new build information
// from the releases Pub/Sub stream. Once read, all builds will be written into
// long term storage.
//
// TODO(juahurta): Return raw builds so that we can use then to trigger
// `NEW_BUILD` configs.
func (f *Fetcher) IngestBuildsFromPubSub() ([]suschPB.BuildInformation, error) {

	ctx := context.Background()

	receiveClient, err := pubsub.InitReceiveClientWithTimer(ctx, projectID, subscriptionName, f.processPSMessage)
	if err != nil {
		return nil, err
	}

	// Blocking receive call.
	err = receiveClient.PullMessages()
	if err != nil {
		return nil, err
	}

	// fmt.Printf("messages: \n%+v\n", messages)

	// No new builds found, return a nil list.
	if len(f.NewBuilds) == 0 {
		return nil, nil
	}

	// Gather all newly processed build images.
	builds := []suschPB.BuildInformation{}

	fmt.Println("reading from chan")
	for {
		build := <-f.NewBuilds
		builds = append(builds, build)

		if len(f.NewBuilds) == 0 {
			break
		}
	}

	return builds, nil
}
