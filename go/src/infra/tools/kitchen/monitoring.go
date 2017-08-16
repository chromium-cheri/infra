// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"infra/tools/kitchen/build"

	"infra/libs/bqschema/buildevent"
	"infra/libs/infraenv"

	cipdVersion "go.chromium.org/luci/cipd/version"
	"go.chromium.org/luci/common/auth"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/milo"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"golang.org/x/net/context"
)

// Monitoring provides facilities to measure and report on the monitored aspects
// of a Kitchen run.
type Monitoring struct {
	*cookRun

	Environ    map[string]string
	Properties map[string]string

	executionStart time.Time
	executionEnd   time.Time
	result         *build.BuildRunResult
}

func (m *Monitoring) beginExecution(c context.Context) { m.executionStart = clock.Now(c) }
func (m *Monitoring) endExecution(c context.Context, result *build.BuildRunResult) {
	m.executionEnd = clock.Now(c)
	m.result = result
}

// sendBuildCompletedReport sends a build completed report to BigQuery event
// monitoring.
func (m *Monitoring) sendBuildCompletedReport(ctx context.Context) error {
	if m.result == nil {
		return errors.New("no execution result is installed")
	}

	m.rebuildEnvironMap()
	m.rebuildPropertyMap()

	// Set up BigQuery client authentication.
	authOpts, err := m.CookFlags.AuthFlags.Options()
	if err != nil {
		return errors.Annotate(err, "failed to generate auth options").Err()
	}
	authOpts.Scopes = []string{bigquery.Scope}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	ts, err := a.TokenSource()
	if err != nil {
		return errors.Annotate(err, "could not get token source").Err()
	}

	// Get a BigQuery client instance.
	client, err := bigquery.NewClient(ctx, infraenv.ChromeInfraEventsProject, option.WithTokenSource(ts))
	if err != nil {
		return errors.Annotate(err, "could not get BigQuery client instance").Err()
	}

	// Send a LegacyBuildCompleted monitoring event.
	if err := m.sendLegacyBuildCompletedEvent(ctx, client); err != nil {
		return errors.Annotate(err, "failed to send legacy build completed monitoring event").Err()
	}

	logging.Infof(ctx, "Successfully sent build completed report(s).")
	return nil
}

func (m *Monitoring) sendLegacyBuildCompletedEvent(c context.Context, client *bigquery.Client) error {
	event, err := m.makeLegacyBuildCompletedEvent(c)
	if err != nil {
		return errors.Annotate(err, "failed to construct legacy build completed event").Err()
	}

	// Uplaod the event via the client.
	ds := client.Dataset(buildevent.LegacyCompletedBuildTable.DatasetId)
	tbl := ds.Table(buildevent.LegacyCompletedBuildTable.TableId)
	up := tbl.Uploader()

	if err := up.Put(c, &event); err != nil {
		return errors.Annotate(err, "failed to push event row to table").Err()
	}
	return nil
}

func (m *Monitoring) makeLegacyBuildCompletedEvent(c context.Context) (*buildevent.LegacyCompletedBuild, error) {
	// Optionally decode the "buildbucket" property, if it exists.
	var bbInfo buildBucketInfo
	if v := m.Properties["buildbucket"]; v != "" {
		bbInfo.Decode(v)
	}

	// Derive some completion values.
	//
	// We determine build scheduling time as the time when the build was created
	// in BuildBucket.
	buildSched := bbInfo.CreatedTime()
	executionDuration := m.executionEnd.Sub(m.executionStart)
	queueDuration := time.Duration(0)
	if !buildSched.IsZero() {
		queueDuration = m.executionStart.Sub(buildSched)
	}

	// Transform our build result into a legacy build completed event.
	event := buildevent.LegacyCompletedBuild{
		Master:              m.Properties["mastername"],
		Builder:             m.Properties["buildername"],
		BuildNumber:         int32(maybeNumber(m.Properties["buildnumber"], 32)),
		BuildSchedMsec:      timeToMsec(buildSched),
		BuildStartedMsec:    timeToMsec(m.executionStart),
		BuildFinishedMsec:   timeToMsec(m.executionEnd),
		HostName:            m.Properties["bot_id"],
		QueueDurationS:      float32(queueDuration.Seconds()),
		ExecutionDurationS:  float32(executionDuration.Seconds()),
		TotalDurationS:      float32((executionDuration + queueDuration).Seconds()),
		PatchURL:            m.getPatchURL(),
		BBucketID:           bbInfo.Build.ID,
		BBucketUserAgent:    bbInfo.Tag("user_agent"),
		HeadRevisionGitHash: m.Properties["got_revision"],

		Recipes: &buildevent.RecipeInfo{
			Repository: m.recipeRepository,
			Revision:   m.recipeRevision,
			Recipe:     m.RecipeName,
		},
	}

	// event.Result / event.FailType
	switch m.result.Annotations.Status {
	case milo.Status_SUCCESS:
		event.Result = buildevent.SUCCESS
	case milo.Status_FAILURE:
		if fd := m.result.Annotations.FailureDetails; fd != nil {
			switch fd.Type {
			case milo.FailureDetails_INFRA:
				event.Result = buildevent.INFRA_FAILURE
			default:
				event.Result = buildevent.FAILURE
			}
		} else {
			event.Result = buildevent.FAILURE
		}
	}

	// event.Category
	switch m.Properties["category"] {
	case "cq":
		event.Category = buildevent.CATEGORY_GIT_CL_TRY
	case "cq_experimental":
		event.Category = buildevent.CATEGORY_CQ_EXPERIMENTAL
	case "git_cl_try":
		event.Category = buildevent.CATEGORY_GIT_CL_TRY
	}

	// event.Swarming
	if v := m.Environ["SWARMING_SERVER"]; v != "" {
		event.Swarming = &buildevent.SwarmingInfo{
			Host:  v,
			RunID: m.Environ["SWARMING_TASK_ID"],
		}
	}

	// event.Kitchen
	if v, err := cipdVersion.GetCurrentVersion(); err == nil {
		event.Kitchen = &buildevent.KitchenInfo{
			Version: v,
		}
	}

	return &event, nil
}

func (m *Monitoring) rebuildEnvironMap() {
	if m.result.Annotations == nil {
		m.Environ = nil
		return
	}
	m.Environ = m.result.Annotations.GetCommand().GetEnviron()
}

func (m *Monitoring) rebuildPropertyMap() {
	m.Properties = make(map[string]string)

	m.forEachStep(func(st *milo.Step) {
		for _, prop := range st.Property {
			m.Properties[prop.Name] = prop.Value
		}
	})
}

func (m *Monitoring) forEachStep(fn func(*milo.Step)) {
	if m.result.Annotations == nil {
		return
	}

	var processStep func(st *milo.Step)
	processStep = func(st *milo.Step) {
		fn(st)
		for _, substep := range st.Substep {
			if sst := substep.GetStep(); sst != nil {
				processStep(sst)
			}
		}
	}

	processStep(m.result.Annotations)
}

func (m *Monitoring) getPatchURL() string {
	switch m.Properties["patch_storage"] {
	case "gerrit":
		return fmt.Sprintf("%s/c/%s/%s", m.Properties["patch_gerrit_url"], m.Properties["patch_issue"], m.Properties["patch_set"])
	default:
		return ""
	}
}

func maybeNumber(v string, size int) int64 {
	if v == "" {
		return 0
	}

	n, err := strconv.ParseInt(v, 10, size)
	if err != nil {
		return 0
	}
	return n
}

type buildBucketInfo struct {
	Build struct {
		Bucket    string   `json:"bucket"`
		CreatedBy string   `json:"created_by"`
		CreatedTS int64    `json:"created_ts"`
		ID        string   `json:"id"`
		LeaseKey  string   `json:"lease_key"`
		Tags      []string `json:"tags"`
	} `json:"build"`
}

func (bb *buildBucketInfo) Decode(v string) {
	_ = json.Unmarshal([]byte(v), bb)
}

// CreatedTime returns the time when a build was created.
//
// If that information is missing or zero, a zero-value Time will be returned.
func (bb *buildBucketInfo) CreatedTime() time.Time {
	if bb.Build.CreatedTS == 0 {
		return time.Time{}
	}

	// "created_ts" is in microseconds. To generate a UNIX time, we need to split
	// it into a seconds and nanoseconds component. "secs" will get the most
	// significant part of the value, and "nsecs" will hold the remainder.
	const microsecondsInASecond = int64(time.Second / time.Microsecond)
	const nanosecondsInAMicrosecond = int64(time.Microsecond / time.Nanosecond)
	secs := bb.Build.CreatedTS / microsecondsInASecond
	nsecs := (bb.Build.CreatedTS - (secs * microsecondsInASecond)) * nanosecondsInAMicrosecond
	return time.Unix(secs, nsecs)
}

func (bb *buildBucketInfo) Tag(k string) string {
	for _, ent := range bb.Build.Tags {
		parts := strings.SplitN(ent, ":", 2)
		switch {
		case parts[0] != k:
			continue
		case len(parts) == 1:
			return ""
		default:
			return parts[1]
		}
	}
	return ""
}

// timeToMsec converts a Time into a count of milliseconds since UNIX epoch.
//
// If v is zero-value, timeToMsec will return 0.
func timeToMsec(v time.Time) int64 {
	if v.IsZero() {
		return 0
	}

	const nanosecondsInAMillisecond = int64(time.Millisecond / time.Nanosecond)
	return v.UnixNano() / nanosecondsInAMillisecond
}
