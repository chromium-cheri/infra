// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"regexp"

	"go.chromium.org/luci/common/errors"
)

// PermilleData contains information on what portion of traffic to opt
// into Prod and Latest.
type PermilleData struct {
	Prod   float64
	Latest float64
}

// The status controls whether we fall back to the default rollout permille or not.
type status string

const (
	// def is default.
	def      status = "def"
	fallback status = "fallback"
)

// matches returns true if and only if pattern and hostname are both nonempty and
// the hostname is an instance of the pattern.
//
// We return an non-nil error if and only if the pattern is empty, the hostname is empty,
// or the regular expression pattern fails to compile.
func matches(pattern string, hostname string) (bool, error) {
	if pattern == "" {
		return false, errors.Reason("matches: pattern cannot be empty").Err()
	}
	if hostname == "" {
		return false, errors.Reason("matches: hostname cannot be empty").Err()
	}
	r, err := regexp.Compile(pattern)
	if err != nil {
		return false, errors.Annotate(err, "matches").Err()
	}
	return r.MatchString(hostname), nil
}

// getLastMatch returns the last match in the config.
func (x *RolloutConfig) getLastMatch(hostname string) (PermilleData, status, error) {
	patterns := x.GetPattern()
	for i := -1 + len(patterns); i >= 0; i-- {
		ok, err := matches(patterns[i].GetPattern(), hostname)
		if err != nil {
			return PermilleData{}, def, errors.Annotate(err, "get specific pattern").Err()
		}

		if ok {
			return PermilleData{
				Prod:   float64(patterns[i].GetProdPermille()),
				Latest: float64(patterns[i].GetLatestPermille()),
			}, def, nil
		}
	}
	return PermilleData{}, fallback, errors.Reason("get specific pattern: falling back").Err()
}

// ComputeProdPermille computes the most applicable prod permille
// for a device.
func (x *RolloutConfig) ComputePermilleData(hostname string) (PermilleData, error) {
	d, status, err := x.getLastMatch(hostname)
	switch {
	case err == nil:
		return d, err
	case status == fallback:
		// Return fallback info.
		return PermilleData{
			Prod:   float64(x.GetProdPermille()),
			Latest: float64(x.GetLatestPermille()),
		}, nil
	default:
		return PermilleData{}, errors.Annotate(err, "compute permille data").Err()
	}

}
