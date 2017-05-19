// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package flakiness implements retries of experimental LUCI builds.
//
// It accepts PubSub messages published by buildbucket for each build
// and retries failed ones at most 2 times.
// This is what CQ does for non-experimental builds.
//
// Other packages of luci-migration app must not depend on the fact that this
// functionality is implemented in this app.
package flakiness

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
)

const retryAttemptTagKey = "luci_migration_retry_attempt"

// Build describes a single Buildbucket build in a pubsub message.
type Build struct {
	ID             string
	Bucket         string
	Status         string
	Result         string
	Tags           []string
	ParametersJSON string `json:"parameters_json"`
}

// BuildMessage is data in PubSub messages that buildbucket publishes.
type BuildMessage struct {
	Build    Build
	Hostname string
}

// HandleNotification retires experimental LUCI builds at most 2 times to deal
// with flakiness.
// This is the same thing CQ does for non-experimental builds
func HandleNotification(c context.Context, b *Build, service *buildbucket.Service) error {
	if b.Result != "FAILURE" || !strings.HasPrefix(b.Bucket, "luci.") {
		return nil
	}

	// Do at most 2 attempts.
	retryAttempt := -1
	for _, t := range b.Tags {
		if k, v := parseTag(t); k == retryAttemptTagKey {
			var err error
			retryAttempt, err = strconv.Atoi(v)
			if err != nil {
				return errors.Annotate(err).Reason("invalid tag %(tag)q").D("tag", t).Err()
			}
			if retryAttempt >= 1 {
				logging.Infof(c, "enough retries for build %s", b.ID)
				// Enough retries.
				return nil
			}
			break
		}
	}

	var parameters struct {
		Properties struct {
			Category string
		}
	}
	if err := json.Unmarshal([]byte(b.ParametersJSON), &parameters); err != nil {
		return errors.Annotate(err).Reason("could not parse parameters_json: %(json)q").
			D("json", b.ParametersJSON).
			Err()
	}

	if parameters.Properties.Category != "cq_experimental" {
		return nil
	}

	logging.Infof(c, "retrying build %s", b.ID)

	// Lock the build via memcache.
	lock := memcache.NewItem(c, "retry-"+b.ID)
	switch err := memcache.Add(c, lock); {
	case err == memcache.ErrNotStored:
		// this build is being handled by someone else
	case err != nil:
		return errors.Annotate(err).Reason("could not lock on build %(id)q").
			D("id", b.ID).
			Transient().
			Err()
	}
	defer memcache.Delete(c, lock.Key())

	// The build is locked. We can retry it now.

	newBuild := &buildbucket.ApiPutRequestMessage{
		Bucket:            b.Bucket,
		ClientOperationId: "luci-migration-retry-" + b.ID,
		ParametersJson:    b.ParametersJSON,
		Tags: []string{
			"user_agent:luci-migration",
			retryAttemptTagKey + ":" + strconv.Itoa(retryAttempt+1),
		},
	}
	for _, t := range b.Tags {
		switch k, _ := parseTag(t); k {
		case "master", "buildset":
			newBuild.Tags = append(newBuild.Tags, t)
		}
	}

	res, err := service.Put(newBuild).Context(c).Do()
	if err != nil {
		if err, ok := err.(*googleapi.Error); ok && (err.Code == http.StatusForbidden || err.Code == http.StatusNotFound) {
			return errors.Annotate(err).Reason("probably not allowed to schedule builds in bucket %(bucket)q").
				D("bucket", newBuild.Bucket).
				Err()

		}

		return errors.Annotate(err).Reason("could not retry build %(id)q").
			D("id", b.ID).
			Transient(). // Retry by returning a transient error
			Err()
	}

	resJSON, err := res.MarshalJSON()
	if err != nil {
		return errors.Annotate(err).Reason("could not marshal JSON response back to JSON").Err()
	}
	logging.Infof(c, "retried build %q: %s", b.ID, resJSON)
	return nil
}

// parseTag parses a buildbucket tag.
func parseTag(tag string) (k, v string) {
	parts := strings.SplitN(tag, ":", 2)
	k = parts[0]
	if len(parts) > 1 {
		v = parts[1]
	}
	return
}
