// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"errors"
	"infra/monitoring/messages"

	bigquery "google.golang.org/api/bigquery/v2"
)

const testResultsQuery = `
  SELECT
    build_number,
    t.actual,
    t.expected,
    master_name,
    builder_name,
    t.test_name,
  FROM
    plx.google.chrome_infra.test_results.last%ddays, UNNEST(tests) AS t
  WHERE
    master_name = @master
  AND
    builder_name = @builder
  AND
    step_name = @step
  AND
    t.test_name = @testname
  ORDER BY
    usec_since_epoch DESC
  LIMIT 30
`

// getBuildersByMaster builds a map with master name keys and a list of builder names
// for each value.
//
// It returns the map and takes a slice of AlertedBuilders that need to be sorted based on their masters.
func getBuildersByMaster(builders []messages.AlertedBuilder) map[string][]string {
	buildersByMaster := map[string][]string{}
	for _, builder := range builders {
		buildersByMaster[builder.Master] = append(buildersByMaster[builder.Master], builder.Name)
	}
	return buildersByMaster
}

// isTestFaillure returns true/false based on whether the given Alert is for BuildFailure.
func isTestFailure(alert messages.Alert) bool {
	bf, ok := alert.Extension.(messages.BuildFailure)
	if ok {
		if bf.Reason.Kind() == "test" {
			return true
		}
	}
	return false
}

// getResultsFromBQRows converts bigquery.TableRows into Results structs.
//
// It returns (results, nil) on success or (nil, error) if a TableCell of a TableRow
// is not in the expected format.
func getResultsFromBQRows(rows []*bigquery.TableRow) ([]messages.Results, error) {
	results := make([]messages.Results, 0, len(rows))
	for _, row := range rows {
		buildNumber, ok := row.F[0].V.(string)
		if !ok {
			return nil, errors.New("query returned non-string build number column")
		}

		testActual, ok := row.F[1].V.(string)
		if !ok {
			return nil, errors.New("query returned non-string test actual column")
		}

		testExpected, ok := row.F[2].V.(string)
		if !ok {
			return nil, errors.New("query returned non-string test expected column")
		}

		results = append(results, messages.Results{buildNumber, testActual, testExpected})
	}
	return results, nil
}
