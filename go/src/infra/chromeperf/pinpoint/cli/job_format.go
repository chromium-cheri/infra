// Copyright 2021 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cli

import (
	"infra/chromeperf/pinpoint"
	"net/url"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/errors"
)

var (
	legacyJobRe    = regexp.MustCompile(`^jobs/legacy-(?P<legacy_id>[a-fA-F1-9][a-fA-F0-9]*)$`)
	legacyJobIDIdx = legacyJobRe.SubexpIndex("legacy_id")
)

const legacyServiceURLBase = "https://pinpoint-dot-chromeperf.appspot.com"

func legacyJobURL(legacyService string, j *pinpoint.Job) (string, error) {
	// Require that j has a Name.
	if len(j.Name) == 0 {
		return "", errors.Reason("invalid job, the Name field is required").Err()
	}
	u, err := url.Parse(legacyService)
	if err != nil {
		return "", errors.Annotate(err, "invalid URL: %s", legacyService).Err()
	}
	m := legacyJobRe.FindStringSubmatch(j.Name)
	if m == nil {
		return "", errors.Reason("unsupported job id format").Err()
	}
	legacyJobID := m[legacyJobIDIdx]
	u.Path += strings.Join([]string{"job", legacyJobID}, "/")
	return u.String(), nil
}
