// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

// Package bbutil contains utility functions and constants for Buildbot.
package bbutil

import (
	"strings"
	"time"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"
)

const (
	StatusCompleted = "COMPLETED"
	ResultFailure   = "FAILURE"
	ResultSuccess   = "SUCCESS"
)

// ParseTag parses a buildbucket tag.
func ParseTag(tag string) (k, v string) {
	parts := strings.SplitN(tag, ":", 2)
	k = parts[0]
	if len(parts) > 1 {
		v = parts[1]
	}
	return
}

// FormatTag formats a tag from a key-value pair.
func FormatTag(k, v string) string {
	return k + ":" + v
}

// ParseTimestamp parses a buildbucket timestamp.
func ParseTimestamp(ts int64) time.Time {
	if ts == 0 {
		return time.Time{}
	}
	return time.Unix(ts/1000000, 0)
}

// BuildTime returns duration from build creation to build compeltion.
func BuildTime(b *buildbucket.ApiBuildMessage) time.Duration {
	return ParseTimestamp(b.CompletedTs).Sub(ParseTimestamp(b.StartedTs))
}
