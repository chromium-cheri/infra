// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"infra/tools/kitchen/build"

	"infra/libs/bqschema/buildevent"
	"infra/libs/bqschema/tabledef"
	"infra/libs/eventupload"
	"infra/libs/infraenv"

	cipdVersion "go.chromium.org/luci/cipd/version"
	"go.chromium.org/luci/common/auth"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/google"
	"go.chromium.org/luci/common/proto/milo"
	"go.chromium.org/luci/common/sync/parallel"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"

	"golang.org/x/net/context"
)

// Monitoring provides facilities to measure and report on the monitored aspects
// of a Kitchen run.
type Monitoring struct {
	*cookRun

	executionStart time.Time
	executionEnd   time.Time
	result         *build.BuildRunResult
}

func (m *Monitoring) beginExecution(ctx context.Context) { m.executionStart = clock.Now(ctx) }
func (m *Monitoring) endExecution(ctx context.Context, result *build.BuildRunResult) {
	m.executionEnd = clock.Now(ctx)
	m.result = result
}

// sendBuildCompletedReport sends a build completed report to BigQuery event
// monitoring.
func (m *Monitoring) sendBuildCompletedReport(ctx context.Context) error {
	if m.result == nil {
		return errors.New("no execution result is installed")
	}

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

	// Generate our events.
	params, err := m.makeCommonEventParams(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to generate common event params").Err()
	}

	// Send events to BigQuery (in parallel).
	_ = parallel.FanOutIn(func(workC chan<- func() error) {
		// Send completed build event.
		workC <- func() error {
			if err := m.sendLegacyBuildCompletedEvent(ctx, client, params); err != nil {
				logging.WithError(err).Errorf(ctx, "Could not send legacy build completed event.")
			}
			return nil
		}

		// Send completed step events.
		workC <- func() error {
			if err := m.sendLegacyStepCompletedEvents(ctx, client, params); err != nil {
				logging.WithError(err).Errorf(ctx, "Could not send legacy step completed events.")
			}
			return nil
		}
	})
	return nil
}

func (m *Monitoring) makeCommonEventParams(ctx context.Context) (*commonMonitoringParams, error) {
	var p commonMonitoringParams
	if m.result.Annotations != nil {
		p.environ = m.result.Annotations.GetCommand().GetEnviron()
		p.properties = make(map[string]string)

		m.forEachStep(func(st *milo.Step) {
			for _, prop := range st.Property {
				p.properties[prop.Name] = prop.Value
			}
		})
	}

	// Load BuildBucket parameters.
	if v := p.properties["buildbucket"]; v != "" {
		p.bbInfo.Decode(v)
	}

	return &p, nil
}

func (m *Monitoring) sendLegacyBuildCompletedEvent(ctx context.Context, client *bigquery.Client, p *commonMonitoringParams) error {
	// Derive some completion values.
	//
	// We determine build scheduling time as the time when the build was created
	// in BuildBucket.
	executionDuration := m.executionEnd.Sub(m.executionStart)
	queueDuration := time.Duration(0)
	if bs := p.buildScheduledTime(); !bs.IsZero() {
		queueDuration = m.executionStart.Sub(bs)
	}

	// Transform our build result into a legacy build completed event.
	event := buildevent.LegacyCompletedBuild{
		Master:              p.master(),
		Builder:             p.builder(),
		BuildNumber:         p.buildNumber(),
		BuildSchedMsec:      timeToMsec(p.buildScheduledTime()),
		BuildStartedMsec:    timeToMsec(m.executionStart),
		BuildFinishedMsec:   timeToMsec(m.executionEnd),
		HostName:            p.properties["bot_id"],
		Result:              getStepLegacyResultEnum(m.result.Annotations),
		QueueDurationS:      float32(queueDuration.Seconds()),
		ExecutionDurationS:  float32(executionDuration.Seconds()),
		TotalDurationS:      float32((executionDuration + queueDuration).Seconds()),
		PatchURL:            p.patchURL(),
		BBucketID:           p.bbInfo.Build.ID,
		BBucketUserAgent:    p.bbInfo.Tag("user_agent"),
		HeadRevisionGitHash: p.properties["got_revision"],

		BuildID:        p.buildID(),
		BuildScheduled: p.buildScheduledTime(),
		BuildStarted:   m.executionStart,
		BuildFinished:  m.executionEnd,
		Recipes: &buildevent.RecipeInfo{
			Repository: m.recipeRepository,
			Revision:   m.recipeRevision,
			Name:       m.RecipeName,
		},
	}

	// event.Category
	switch p.properties["category"] {
	case "cq":
		event.Category = buildevent.CATEGORY_GIT_CL_TRY
	case "cq_experimental":
		event.Category = buildevent.CATEGORY_CQ_EXPERIMENTAL
	case "git_cl_try":
		event.Category = buildevent.CATEGORY_GIT_CL_TRY
	}

	// event.Swarming
	if v := p.swarmingHost(); v != "" {
		event.Swarming = &buildevent.SwarmingInfo{
			Host:  v,
			RunID: p.swarmingRunID(),
		}
	}

	// event.Kitchen
	if v, err := cipdVersion.GetCurrentVersion(); err == nil {
		event.Kitchen = &buildevent.KitchenInfo{
			Version: v.InstanceID,
		}
	}

	return eventupload.Upload(ctx, client, &buildevent.LegacyCompletedBuildTable, event)
}

func (m *Monitoring) sendLegacyStepCompletedEvents(ctx context.Context, client *bigquery.Client, p *commonMonitoringParams) error {
	var events []interface{}
	stepNumber := int32(0)
	m.forEachStep(func(st *milo.Step) {
		if st.Name == "" {
			// Skip root step.
			return
		}

		event, err := m.makeLegacyStepCompletedEvent(ctx, p, st)
		if err != nil {
			logging.WithError(err).Errorf(ctx, "Failed to create completed step event for %q.", st.Name)
		}

		// Assign a step number.
		event.StepNumber = stepNumber
		stepNumber++

		events = append(events, event)
	})

	return eventupload.Upload(ctx, client, &buildevent.LegacyCompletedStepTable, events...)
}

func (m *Monitoring) makeLegacyStepCompletedEvent(ctx context.Context, p *commonMonitoringParams, st *milo.Step) (
	*buildevent.LegacyCompletedStep, error) {

	stepStarted := google.TimeFromProto(st.Started)
	stepFinished := google.TimeFromProto(st.Ended)

	stepDuration := time.Duration(0)
	if !(stepStarted.IsZero() || stepFinished.IsZero()) {
		stepDuration = stepFinished.Sub(stepStarted)
	}

	event := buildevent.LegacyCompletedStep{
		Master:           p.master(),
		Builder:          p.builder(),
		BuildNumber:      p.buildNumber(),
		BuildSchedMsec:   timeToMsec(p.buildScheduledTime()),
		StepName:         st.Name,
		StepText:         strings.Join(st.Text, "\n"),
		StepNumber:       0, // Will be populated by caller.
		HostName:         p.hostname(),
		Result:           getStepLegacyResultEnum(st),
		StepStartedMsec:  timeToMsec(stepStarted),
		StepDurationS:    float32(stepDuration.Seconds()),
		PatchURL:         p.patchURL(),
		Project:          "",
		BBucketID:        p.bbInfo.Build.ID,
		BBucketUserAgent: p.bbInfo.Tag("user_agent"),

		BuildID:      p.buildID(),
		StepStarted:  stepStarted,
		StepFinished: stepFinished,
	}

	return &event, nil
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

func getStepLegacyResultEnum(st *milo.Step) buildevent.LegacyResult {
	if st == nil {
		return buildevent.UNKNOWN
	}

	// event.Result / event.FailType
	switch st.Status {
	case milo.Status_SUCCESS:
		return buildevent.SUCCESS
	case milo.Status_FAILURE:
		if fd := st.FailureDetails; fd != nil {
			switch fd.Type {
			case milo.FailureDetails_INFRA:
				return buildevent.INFRA_FAILURE
			default:
				return buildevent.FAILURE
			}
		} else {
			return buildevent.FAILURE
		}

	default:
		return buildevent.UNKNOWN
	}
}

type commonMonitoringParams struct {
	environ    map[string]string
	properties map[string]string

	bbInfo buildBucketInfo
}

func (p *commonMonitoringParams) hostname() string { return p.properties["bot_id"] }
func (p *commonMonitoringParams) master() string   { return p.properties["mastername"] }
func (p *commonMonitoringParams) builder() string  { return p.properties["buildername"] }
func (p *commonMonitoringParams) buildNumber() int32 {
	return int32(maybeNumber(p.properties["buildnumber"], 32))
}

func (p *commonMonitoringParams) buildScheduledTime() time.Time { return p.bbInfo.CreatedTime() }

func (p *commonMonitoringParams) patchURL() string {
	// Generate our patch URL.
	switch p.properties["patch_storage"] {
	case "gerrit":
		return fmt.Sprintf("%s/c/%s/%s", p.properties["patch_gerrit_url"], p.properties["patch_issue"], p.properties["patch_set"])
	default:
		return ""
	}
}

func (p *commonMonitoringParams) swarmingHost() string {
	if v := p.environ["SWARMING_SERVER"]; v != "" {
		if u, err := url.Parse(v); err == nil {
			return u.Host
		}
	}
	return ""
}

func (p *commonMonitoringParams) swarmingRunID() string { return p.environ["SWARMING_TASK_ID"] }

// buildID generates a build ID.
//
// Currently, we will try and use the BuildBucket ID. If none of our
// uniqueness parameters geneate a build ID, we will not create one.
func (p *commonMonitoringParams) buildID() string {
	switch {
	case p.bbInfo.Hostname != "" && p.bbInfo.Build.ID != "":
		return fmt.Sprintf("builbucket/%s/%s", p.bbInfo.Hostname, p.bbInfo.Build.ID)
	case p.swarmingHost() != "" && p.swarmingRunID() != "":
		return fmt.Sprintf("swarming/%s/%s", p.swarmingHost(), p.swarmingRunID())
	default:
		return ""
	}
}

type buildBucketInfo struct {
	Hostname string `json:"hostname"`
	Build    struct {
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

// monitoringEvent is a single monitoring event. It is a combination of a
// populated BigQuery schema struct and the BigQuery table that the event should
// be loaded into.
type monitoringEvent struct {
	table *tabledef.TableDef
	row   interface{}
}
