// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	bbapi "github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
	"github.com/luci/luci-go/common/errors"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/retry"

	"golang.org/x/net/context"
	"google.golang.org/api/googleapi"
)

const maxBuildBucketResults = 500

// buildBotURLRegexp matches a BuildBot build URL:
//
// http://build.chromium.org/p/<master>/builders/<builder>/builds/<number>
var buildBotURLRegexp = regexp.MustCompile("http(s)?://.+/[pi]/([^/]+)/builders/([^/]+)/builds/(.+)")

func buildBucketSearch(c context.Context, svc *bbapi.Service, buckets []string, tags []string,
	result, failureReason string, max int) ([]*bbapi.ApiBuildMessage, error) {
	if max <= 0 || max > maxBuildBucketResults {
		max = maxBuildBucketResults
	}

	c = log.SetFields(c, log.Fields{
		"buckets":       buckets,
		"tags":          tags,
		"basePath":      svc.BasePath,
		"result":        result,
		"failureReason": failureReason,
		"max":           max,
	})
	log.Debugf(c, "Issuing BuildBucket Search().")

	var (
		builds []*bbapi.ApiBuildMessage
		curs   string
	)
	for {
		remaining := max - len(builds)
		if remaining <= 0 {
			break
		}

		req := svc.Search().
			Context(c).
			Bucket(buckets...).
			Tag(tags...)
		if result != "" {
			req = req.Result(result)
		}
		if failureReason != "" {
			req = req.FailureReason(failureReason)
		}

		// Apply build and cursor constraints.
		req = req.MaxBuilds(int64(remaining))
		if curs != "" {
			req = req.StartCursor(curs)
		}

		var res *bbapi.ApiSearchResponseMessage
		err := retry.Retry(c, retry.TransientOnly(retry.Default), func() error {
			var err error
			if res, err = req.Do(); err != nil {
				// If this is a transient error, wrap it in a transient wrapper.
				if apiErr, ok := err.(*googleapi.Error); ok {
					if apiErr.Code >= http.StatusInternalServerError {
						err = errors.WrapTransient(err)
					}
				}
				return err
			}
			return nil
		}, func(err error, delay time.Duration) {
			log.Fields{
				log.ErrorKey: err,
				"delay":      delay,
			}.Warningf(c, "Transient error during Search(), retrying after delay.")
		})
		if err != nil {
			return nil, errors.Annotate(err).InternalReason("BuildBucket Search() error").Err()
		}
		if err := res.Error; err != nil {
			return nil, errors.Annotate(makeBuildBucketError(err)).InternalReason("error during Search()").Err()
		}

		builds = append(builds, res.Builds...)

		curs = res.NextCursor
		if curs == "" {
			break
		}
	}

	log.Fields{
		"buildCount": len(builds),
	}.Debugf(c, "Successfully retrieved builds.")
	return builds, nil
}

func makeBuildBucketError(e *bbapi.ApiErrorMessage) error {
	return errors.Reason("BuildBucket error: %(message)s").
		D("message", e.Message).
		D("reason", e.Reason).
		Err()
}

func splitTag(v string) (key string, value string) {
	switch parts := strings.SplitN(v, ":", 2); len(parts) {
	case 2:
		value = parts[1]
		fallthrough

	case 1:
		key = parts[0]
	}
	return
}

func assembleTag(k, v string) string { return strings.Join([]string{k, v}, ":") }
