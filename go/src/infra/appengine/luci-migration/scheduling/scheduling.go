// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package scheduling schedules a LUCI build for each Buildbot build.
//
// It accepts PubSub messages published by buildbucket for each build.
// If it is a Buildbot build for a builder that we want to migrate,
// schedules an equivalent LUCI build, for a percentage of CLs.
// If it is a failed LUCI build, retries at most 2 times.
//
// Other packages of luci-migration app must not depend on the fact that this
// functionality is implemented in this app.
package scheduling

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/context"

	"google.golang.org/api/googleapi"

	"github.com/luci/gae/service/memcache"
	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/logging"

	"crypto/sha256"
	"google.golang.org/genproto/googleapis/bigtable/v2"
	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/config"
	"infra/appengine/luci-migration/storage"
	"github.com/luci/gae/service/datastore"
)

const (
	retryAttemptTagKey = "luci_migration_retry_attempt"
	origBuildIDTagKey  = "luci_migration_orig_build_id"
)

// Build describes a single Buildbucket build in a pubsub message.
type Build struct {
	ID             string
	Bucket         string
	Status         string
	Result         string
	ResultDetailsJSON  string `json:"result_details_json"`
	Tags           []string
	ParametersJSON string `json:"parameters_json"`
}

// HandleNotification retires failed experimental LUCI builds at most 2 times.
func HandleNotification(c context.Context, build *Build, bbService *buildbucket.Service) error {
	switch {
	case build.Result == bbutil.ResultFailure && strings.HasPrefix(build.Bucket, "luci."):
		// Note that result==FAILURE builds include infra-failed builds.
		return handleFailedLUCIBuild(c, build, bbService)

	case build.Status == bbutil.StatusCompleted && strings.HasPrefix(build.Bucket, "master."):
		return handleCompletedBuildbotBuild(c, build, bbService)

	default:
		return nil
	}
}

// shouldExperiment deterministically returns true if experiments must be done
// for the buildset.
func shouldExperiment(buildSet string, percentage int) bool {
	switch {
	case percentage <= 0:
		return false
	case percentage >= 100:
		return true
	default:
		return sha256.Sum256([]byte(buildSet))[0]*100 <= percentage*255
	}
}

func handleCompletedBuildbotBuild(c context.Context, build *Build, bbService *buildbucket.Service) error {
	buildSet := bbutil.BuildSet(build)
	if buildSet == "" {
		return nil
	}

	// Is it a builder that we care about?
	builder := &storage.Builder{ID: storage.BuilderID{
		Master:  strings.TrimPrefix(build.Bucket, "master."),
		Builder: bbutil.Builder(build),
	}}
	switch err := datastore.Get(c, builder); {
	case err == datastore.ErrNoSuchEntity:
		return nil
	case err != nil:
		return errors.Annotate(err).Reason("could not read builder %(id)q").D(&builder.ID).Err()
	}
	if builder.SchedulingType != config.SchedulingType_TRYJOBS {
		return nil
	}

	// Should we experiment with this CL?
	if !shouldExperiment(buildSet, builder.Percentage) {
		return nil
	}

	// Retrieve "got_revision"
	var resultDetails struct {
		Properties struct {
			GotRevision string `json:"got_revision"`
	   }
	}
	if err := json.NewDecoder(strings.NewReader(build.ResultDetailsJSON)).Decode(&resultDetails); err != nil {
		return errors.Annotate(err).Reason("could not parse buildbot build result details").Err()
	}
	if resultDetails.Properties.GotRevision == "" {
		logging.Warningf(c, "no got_revision in build %s", build.ID)
		return nil
	}

	// Modify the build to look like a LUCI build
	luciBuild := &(*build)
	luciBuild.Bucket = builder.LUCIBuildbucketBucket
	var parameters map[string]interface{}
	if err := json.Unmarshal([]byte(luciBuild.ParametersJSON), parameters); err != nil {
		return err
	}

	parameters["builder_name"] = builder.LUCIBuildbucketBuilder

	var props map[string]interface{}
	if propsRaw, ok := parameters["properties"]; ok {
		props, ok = propsRaw.(map[string]interface{})
		if !ok {
			return errors.New("properties is not a JSON object")
		}
	} else {
		props = map[string]interface{}{}
		parameters["properties"] = props
	}

	props["revision"] = resultDetails.Properties.GotRevision
	luciBuild.ParametersJSON = string(json.Marshal(parameters))

	return withLock(c, build.ID, func() error {
		logging.Infof(c, "scheduling LUCI build for Buildbot build %s", build.ID)
		return retry(c, luciBuild, 0, build.ID, bbService)
	})
}

func handleFailedLUCIBuild(c context.Context, build *Build, bbService *buildbucket.Service) error {
	// Do at most 2 attempts.
	retryAttempt := -1
	origBuildID := ""
	for _, t := range build.Tags {
		switch k, v := bbutil.ParseTag(t); k {
		case retryAttemptTagKey:
			var err error
			retryAttempt, err = strconv.Atoi(v)
			if err != nil {
				return errors.Annotate(err).Reason("invalid tag %(tag)q").D("tag", t).Err()
			}
		case origBuildIDTagKey:
			origBuildID = v
		}
	}
	switch {
	case retryAttempt == -1:
		origBuildID = build.ID
	case retryAttempt >= 0 && origBuildID == "":
		return errors.Reason("build has a retry attempt %(attempt)d, but no orig build id").
			D("attempt", retryAttempt).
			Err()
	case retryAttempt >= 1:
		logging.Infof(c, "enough retries for build %s", origBuildID)
		return nil
	}

	var parameters struct {
		Properties struct {
			Category string
		}
	}
	if err := json.Unmarshal([]byte(build.ParametersJSON), &parameters); err != nil {
		return errors.Annotate(err).Reason("could not parse parameters_json: %(json)q").
			D("json", build.ParametersJSON).
			Err()
	}

	if parameters.Properties.Category != "cq_experimental" {
		return nil
	}

	// This build should be retried.
	return withLock(c, build.ID, func() error {
		logging.Infof(c, "retrying build %s", build.ID)
		return retry(c, build, retryAttempt, origBuildID, bbService)
	})
}

func withLock(c context.Context, buildID string, f func() error) error {
	// Lock the build via memcache.
	lock := memcache.NewItem(c, "retry-build-"+buildID)
	switch err := memcache.Add(c, lock); {
	case err == memcache.ErrNotStored:
		logging.Infof(c, "build %s is locked, letting go", buildID)
		return nil

	case err != nil:
		return errors.Annotate(err).Reason("could not lock on build %(id)s").D("id", buildID).Err()
	}

	if err := f(); err != nil {
		if lockErr := memcache.Delete(c, lock.Key()); lockErr != nil {
			// too bad. The analysis algorithm will ignore this patchset.
			logging.WithError(lockErr).Errorf(c, "could not unlock build")
		}
		return err
	}

	return nil
}

func retry(c context.Context, build *Build, attempt int, origBuildID string, bb *buildbucket.Service) error {
	newBuild := &buildbucket.ApiPutRequestMessage{
		Bucket:            build.Bucket,
		ClientOperationId: "luci-migration-retry-" + build.ID,
		ParametersJson:    build.ParametersJSON,
		Tags: []string{
			"user_agent:luci-migration",
			bbutil.FormatTag(origBuildIDTagKey, origBuildID),
			bbutil.FormatTag(retryAttemptTagKey, strconv.Itoa(attempt+1)),
		},
	}
	for _, t := range build.Tags {
		switch k, _ := bbutil.ParseTag(t); k {
		// Buildbucket has two types of tags: initial and auto-generated.
		// The auto-generated tags, such as "builder", should not be included
		// in the Put request because buildbucket server will generate upon
		// putting a build.
		// The only tag that really matters for luci-migration app is "buildset"
		// but we add "master" too to simplify potential searching.
		case "master", "buildset":
			newBuild.Tags = append(newBuild.Tags, t)
		}
	}

	res, err := bb.Put(newBuild).Context(c).Do()
	if err != nil {
		if err, ok := err.(*googleapi.Error); ok && (err.Code == http.StatusForbidden || err.Code == http.StatusNotFound) {
			// Retries won't help. Return a non-transient error.
			// The bucket should be configured first, it is OK to skip some
			// builds.
			return errors.Annotate(err).Reason("not allowed to schedule builds in bucket %(bucket)q").
				D("bucket", newBuild.Bucket).
				Err()

		}

		return errors.Annotate(err).Reason("could not retry build %(id)q").
			D("id", build.ID).
			Transient(). // Cause a retry by returning a transient error
			Err()
	}

	resJSON, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		panic(errors.Annotate(err).Reason("could not marshal JSON response back to JSON").Err())
	}
	logging.Infof(c, "retried build %s: %s", build.ID, resJSON)
	return nil
}
