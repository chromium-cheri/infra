// Copyright 2020 The Chromium Authors.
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
	"strings"

	"go.chromium.org/luci/common/data/text"
)

type batchExperimentTelemetryTerminate struct {
	waitForJobMixin
	jobs_filename string
}

func (e *batchExperimentTelemetryTerminate) RegisterFlags(p Param) {
	e.Flags.StringVar(&e.jobs_filename, "jobs-filename", "", text.Doc(`
		CSV containing a set of jobs to be terminated.
		Any cell containing an https://pinpoint-dot-chromeperf.appspot.com URL will be terminated.
		`))
}

func (e *batchExperimentTelemetryTerminate) Run(ctx context.Context, a subcommands.Application, args []string) error {
	file, err := os.Open(e.jobs_filename)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.batch_cfg, err).Err()
	}

	scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        for _, cell := strings.Split(scanner.Text(), ",") {
			if strings.Contains(cell, "https://pinpoint-dot-chromeperf.appspot.com") {
				
			}
		}
    }
}