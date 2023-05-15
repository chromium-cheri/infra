// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"

	"infra/libs/git"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/build"
)

type Thresholds map[string]BucketThresholds
type BucketThresholds map[string]BuilderThresholds
type BuilderThresholds struct {
	Default         string               `json:"_default"`
	BuildTime       PercentileThresholds `json:"build_time"`
	FailRate        AverageThresholds    `json:"fail_rate"`
	InfraFailRate   AverageThresholds    `json:"infra_fail_rate"`
	PendingTime     PercentileThresholds `json:"pending_time"`
	TestPendingTime PercentileThresholds `json:"test_pending_time"`
}

type PercentileThresholds struct {
	P50Mins float32 `json:"p50_mins"`
	P95Mins float32 `json:"p95_mins"`
	P99Mins float32 `json:"p99_mins"`
}

type AverageThresholds struct {
	Average float32 `json:"average"`
}

func getThresholds(buildCtx context.Context) (*Thresholds, error) {
	var err error
	step, ctx := build.StartStep(buildCtx, "Get thresholds")
	defer func() { step.End(err) }()

	step.SetSummaryMarkdown("Reading thresholds from https://chromium.googlesource.com/chromium/src/+/refs/heads/main/infra/config/generated/health-specs/health-specs.json")

	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, auth.Options{Scopes: []string{gitiles.OAuthScope}})
	httpClient, err := authenticator.Client()
	if err != nil {
		return nil, errors.Annotate(err, "Initializing Auth").Err()
	}

	client, err := git.NewClient(ctx, httpClient, "chromium-review.googlesource.com", "chromium.googlesource.com", "chromium/src", "main")
	if err != nil {
		return nil, errors.Annotate(err, "Initializing Gitiles client").Err()
	}

	thresholdsString, err := client.GetFile(ctx, "infra/config/generated/health-specs/health-specs.json")
	if err != nil {
		return nil, errors.Annotate(err, "Downloading thresholds").Err()
	}

	var thresholds Thresholds
	err = json.Unmarshal([]byte(thresholdsString), &thresholds)
	if err != nil {
		return nil, errors.Annotate(err, "Unmarshalling thresholds").Err()
	}

	err = validateThresholds(thresholds)
	if err != nil {
		return nil, errors.Annotate(err, "Validating thresholds").Err()
	}

	return &thresholds, nil
}

func validateThresholds(thresholds Thresholds) error {
	if defaultBucketThresholds, ok := thresholds["_default"]; !ok {
		return errors.New("Default thresholds not found (bucket)")
	} else if defaultBuilderThresholds, ok := defaultBucketThresholds["_default"]; !ok {
		return errors.New("Default thresholds not found (builder)")
	} else if defaultBuilderThresholds.BuildTime.P50Mins == 0 {
		return errors.New("Default thresholds P50 build was 0 minutes")
	}

	return nil
}

func belowThresholds(row Row, thresholds BuilderThresholds) (bool, string) {
	const suffix = " for the last 7 days of builds."
	explanation := ""
	healthy := true
	if row.BuildMinsP50 > thresholds.BuildTime.P50Mins {
		healthy = false
		explanation = "Builder was above the P50 build time threshold" + suffix
	}
	if row.BuildMinsP95 <= thresholds.BuildTime.P95Mins {
		healthy = false
		explanation = "Builder was above the P95 build time threshold" + suffix
	}
	if row.FailRate <= thresholds.FailRate.Average {
		healthy = false
		explanation = "Builder was above the average failure rate threshold" + suffix
	}
	if row.InfraFailRate <= thresholds.InfraFailRate.Average {
		healthy = false
		explanation = "Builder was above the average infra failure rate threshold" + suffix
	}
	if row.PendingMinsP50 <= thresholds.PendingTime.P50Mins {
		healthy = false
		explanation = "Builder was above the P50 pending time threshold" + suffix
	}
	if row.PendingMinsP95 <= thresholds.PendingTime.P95Mins {
		healthy = false
		explanation = "Builder was above the P95 pending time threshold" + suffix
	}

	return healthy, explanation
}
