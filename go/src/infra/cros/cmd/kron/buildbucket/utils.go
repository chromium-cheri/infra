// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildbucket

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"

	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/cros_test_platform"
	bb "go.chromium.org/luci/buildbucket/proto"

	"infra/cros/cmd/kron/ctprequest"
	"infra/cros/cmd/kron/metrics"
)

var (
	ctpBuilderIDProd = bb.BuilderID{
		Project: "chromeos",
		Bucket:  "testplatform",
		Builder: "cros_test_platform",
	}
	ctpBuilderIDStaging = bb.BuilderID{
		Project: "chromeos",
		Bucket:  "testplatform",
		Builder: "cros_test_platform-dev",
	}
)

// generateProperties takes a CrosTestPlatformProperties and conerts it into structpb.Struct type
func generateProperties(ctpRequestInputProps *ctppb.CrosTestPlatformProperties) (*structpb.Struct, error) {
	// Transform the properties proto into a json string.
	msgJSON, err := protojson.Marshal(ctpRequestInputProps)
	if err != nil {
		return nil, err
	}

	// Now that we have the raw json unmarshal, transform the text into the
	// "generic" proto struct. This "generic" proto struct type is required by
	// the BuildBucket API.
	// NOTE: The default unmarshall-er from the protojson package does not throw
	// errors on unknown JSON fields. This is required because the generic
	// struct and CTP struct do not share any field names. If a different
	// unmarshall-er is chosen down the line, ensure that this functionality is
	// maintained.
	properties := &structpb.Struct{}
	err = protojson.Unmarshal(msgJSON, properties)
	if err != nil {
		return nil, err
	}
	return properties, nil
}

// getBuilder fetches the builder based on if execution is in prod env
func getBuilder(isProd bool) *bb.BuilderID {
	// Based on the isProd flag choose the corresponding builder identification.
	builder := &ctpBuilderIDStaging
	if isProd {
		builder = &ctpBuilderIDProd
	}
	return builder
}

// getScheduleRequest generates a BuildBucket schedule build request.
func getScheduleRequest(suiteName, configName string, dryRun bool, builder *bb.BuilderID, properties *structpb.Struct) *bb.ScheduleBuildRequest {
	return &bb.ScheduleBuildRequest{
		Builder:    builder,
		Properties: properties,
		DryRun:     dryRun,
		// These tags will appear on the Milo UI and will help us search for
		// builds in plx.
		Tags: []*bb.StringPair{
			{
				Key:   "kron-run",
				Value: metrics.GetRunID(),
			},
			{
				Key:   "suite",
				Value: suiteName,
			},
			{
				Key:   "label-suite",
				Value: suiteName,
			},
			{
				Key:   "user_agent",
				Value: "kron",
			},
			{
				Key:   "suite-scheduler-config",
				Value: configName,
			},
		},
	}
}

// extractBuildTarget finds chromeos build and extracts build target name from list of software dependencies in ctp request
func extractBuildTarget(softwareDependency []*requestpb.Request_Params_SoftwareDependency) string {
	for _, dep := range softwareDependency {
		if ctprequest.IsChromeosBuild(dep) {
			parts := strings.Split(dep.GetChromeosBuild(), "/")
			if len(parts) < 2 {
				return ""
			}
			targetPart := parts[0]

			// Extract the build target before "-release"
			releaseIndex := strings.Index(targetPart, "-release")
			buildTarget := targetPart[:releaseIndex]

			return buildTarget
		}
	}
	return ""
}

// addToCtpRequestInputProps creates a unique key and uses it to add the ctp request to ctpRequestInputProps
func addToCtpRequestInputProps(ctpRequestInputProps *ctppb.CrosTestPlatformProperties, request *requestpb.Request, configName, suiteName string) {
	buildTarget := extractBuildTarget(request.GetParams().GetSoftwareDependencies())
	if buildTarget == "" {
		buildTarget = request.Params.SoftwareAttributes.BuildTarget.Name + uuid.New().String()
	}
	key := fmt.Sprintf("%s.%s.%s", buildTarget, configName, suiteName)
	ctpRequestInputProps.Requests[key] = request
}

// getBuildImage fetches the chromeosbuild image from a ctprequest
func getBuildImage(request *requestpb.Request) (string, error) {
	image := ""
	for _, dep := range request.Params.SoftwareDependencies {

		// The SoftwareDependencies proto type includes many types of deps,
		// so search for one which can provide the image value.
		if dep.GetChromeosBuild() != "" {
			image = dep.GetChromeosBuild()
			break
		}
	}

	// A CTP request cannot function with a nil image value so throw an
	// error here.
	if image == "" {
		return "", fmt.Errorf("no ChromeOS build found")
	}
	return image, nil
}

// appendTagToSchedulerRequest adds key and value as a tag to build bucket schedule request
func appendTagToSchedulerRequest(request *bb.ScheduleBuildRequest, key, value string) {
	request.Tags = append(request.Tags,
		&bb.StringPair{
			Key:   key,
			Value: value,
		})
}
