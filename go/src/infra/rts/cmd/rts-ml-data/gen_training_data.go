// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"infra/rts"
	"infra/rts/filegraph/git"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	luciflag "go.chromium.org/luci/common/flag"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/luci/common/cli"
)

func cmdGenTrainingData(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `gen-training-data -out <path> -day <date> -builder <builder>`,
		ShortDesc: "Generate features and labels for ML model",
		LongDesc: text.Doc(`
			Generate features and labels for ML model

			Flags -day -out -model-dir are required.
		`),
		CommandRun: func() subcommands.CommandRun {
			r := &genTraingData{}
			r.authOpt = authOpt
			r.Flags.StringVar(&r.modelDir, "model-dir", "", text.Doc(`
				Path to the directory with the model files.
				Normally it is coming from CIPD package "chromium/rts/model"
				and precomputed by "rts-chromium create-model" command.
			`))
			r.Flags.StringVar(&r.out, "out", "", text.Doc(`
				Filename to write csv training data to. If it already exists
				the file will be appended to.
			`))
			r.Flags.StringVar(&r.testSuite, "test-suite", "", text.Doc(`
				Test suite to get training data for.
			`))
			r.Flags.StringVar(&r.builder, "builder", "", text.Doc(`
				Builder to get training data for.
			`))
			r.Flags.Var(luciflag.Date(&r.startDate), "from", text.Doc(`
				Fetch results starting on this day. Stability information will
				be gathered based on this day.
				format: yyyy-mm-dd
			`))
			r.Flags.Var(luciflag.Date(&r.endDate), "to", text.Doc(`
				Fetch results up to this date. By default only the start-day
				will be gathered
				format: yyyy-mm-dd
			`))
			r.Flags.IntVar(&r.downSample, "down-sample", 1000, text.Doc(`
				The factor to down sample passes by to increase the number of
				failures. A value less than or equal to 0 will result in no
				down sampling
			`))
			r.Flags.IntVar(&r.maxClFailures, "max-cl-failures", 100, text.Doc(`
				The max failures in a single CL to include the CL.
			`))
			r.Flags.BoolVar(&r.ignorePassedBuilds, "ignore-passed-builds", false,
				"Whether or not to ignore results from builds that passed")
			r.Flags.BoolVar(&r.onlyTestFailures, "only-test-failures", false, text.Doc(`
				"Only return failure entries (intended for creating test sets to
				compare to RTS framework)
			`))
			return r
		},
	}
}

func (r *genTraingData) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := r.ValidateFlags(); err != nil {
		return r.done(err)
	}

	ctx := cli.GetContext(a, r, env)

	if err := r.GenTrainData(ctx); err != nil {
		return r.done(err)
	}
	return 0
}

func (r *genTraingData) GenTrainData(ctx context.Context) error {
	r.loadInput(ctx)
	file, err := os.Create(r.out)
	if err != nil {
		return err
	}
	csvWriter := csv.NewWriter(file)
	defer file.Close()
	r.writeCsvHeader(csvWriter)

	bqClient, err := newBQClient(ctx, auth.NewAuthenticator(ctx, auth.InteractiveLogin, *r.authOpt))
	if err != nil {
		return errors.Annotate(err, "failed to create BigQuery client").Err()
	}

	if r.endDate.Before(r.startDate) {
		r.endDate = r.startDate
	}

	day := r.startDate
	currentClCount := 0
	fmt.Printf("Calculating distances\n")
	for !day.After(r.endDate) {
		changelists, err := r.queryResults(ctx, bqClient, day)
		if err != nil {
			return errors.Annotate(err, "failed to retrieve query results").Err()
		}

		for _, changelist := range changelists {
			if changelist.FailedTestsCount > r.maxClFailures {
				// Ignore CLs with too many failures
				continue
			}
			r.calcChangelistDistances(changelist)

			currentClCount += 1
			if currentClCount%100 == 0 {
				fmt.Printf("Processed %d patchsets\n", currentClCount)
			}
			r.writeCsvRows(changelist, csvWriter)
		}
		day = day.AddDate(0, 0, 1)
	}
	return nil
}

func (r *genTraingData) calcChangelistDistances(cl bqChangelist) {
	// Find distances for the last patchset
	if cl.AffectedFilesCount > 100 {
		for _, row := range cl.TestResults {
			row.UseDistance = false
		}
		return
	} else {
		var testFileToResults = make(map[string][]*testResult)
		for i := range cl.TestResults {
			testFileToResults[cl.TestResults[i].Filename] = append(testFileToResults[cl.TestResults[i].Filename], &cl.TestResults[i])
		}
		foundFiles := 0
		r.strategy.RunQuery(cl.AffectedFiles, func(name string, af rts.Affectedness) (keepGoing bool) {
			if entry, ok := testFileToResults[name]; ok {
				for _, result := range entry {
					result.Distance = af.Distance
					result.UseDistance = true
				}
				foundFiles += 1

				if len(testFileToResults) == foundFiles {
					return false
				}
			}
			return true
		})
	}
}

func (r *genTraingData) writeCsvHeader(csvWriter *csv.Writer) error {
	return csvWriter.Write([]string{
		"ResultId",
		"TestName",
		"TestId",
		"OneWeekFailCount",
		"OneWeekRunCount",
		"Distance",
		"Failed",
	})
}

func (s *genTraingData) writeCsvRows(changelist bqChangelist, csvWriter *csv.Writer) {
	for _, testResult := range changelist.TestResults {
		var distString string
		if testResult.UseDistance {
			distString = fmt.Sprintf("%v", testResult.Distance)
		} else {
			distString = ""
		}
		row := []string{
			strings.ReplaceAll(testResult.ResultId, ",", ";"),
			strings.ReplaceAll(testResult.TestName, ",", ";"),
			strings.ReplaceAll(testResult.TestId, ",", ";"),
			fmt.Sprintf("%v", testResult.OneWeekFailCount),
			fmt.Sprintf("%v", testResult.OneWeekRunCount),
			distString,
			fmt.Sprintf("%v", testResult.Failed),
		}
		csvWriter.Write(row)
	}
}

func (r *genTraingData) ValidateFlags() error {
	switch {
	case r.out == "":
		return errors.New("-out is required")
	case r.startDate.IsZero():
		return errors.New("-day is required")
	case r.modelDir == "":
		return errors.New("the -model-dir is required")
	default:
		return nil
	}
}

func (r *genTraingData) queryResults(ctx context.Context, bqClient *bigquery.Client, day time.Time) ([]bqChangelist, error) {
	q := bqClient.Query(filtersQuery)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "runDate", Value: day},
		{Name: "testSuite", Value: r.testSuite},
		{Name: "builder", Value: r.builder},
		{Name: "downSample", Value: r.downSample},
		{Name: "ignorePassedBuilds", Value: r.ignorePassedBuilds},
		{Name: "onlyTestFailures", Value: r.onlyTestFailures},
	}

	fmt.Printf("Querying for entries %s\n", day.String())
	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	rows := []bqChangelist{}
	row := &bqChangelist{}
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Read the next row.
		switch err := it.Next(row); {
		case err == iterator.Done:
			return rows, ctx.Err()
		case err != nil:
			return nil, err
		}

		rows = append(rows, *row)
	}
}

// loadInput loads all the input of the subcommand.
func (r *genTraingData) loadInput(ctx context.Context) error {
	fmt.Printf("Loading model\n")
	gitGraphDir := filepath.Join(r.modelDir, "git-file-graph")
	return r.loadGraph(filepath.Join(gitGraphDir, "graph.fg"))
}

func (r *genTraingData) loadGraph(fileName string) error {
	f, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer f.Close()
	r.strategy.Graph = &git.Graph{}
	return r.strategy.Graph.Read(bufio.NewReader(f))
}

type genTraingData struct {
	baseCommandRun

	startDate          time.Time
	endDate            time.Time
	testSuite          string
	builder            string
	downSample         int
	maxClFailures      int
	ignorePassedBuilds bool
	onlyTestFailures   bool

	out      string
	modelDir string
	strategy git.SelectionStrategy
	file     *os.File

	authOpt       *auth.Options
	authenticator *auth.Authenticator
	http          *http.Client
}

type bqChangelist struct {
	ChangeId           string       `bigquery:"change_id"`
	FailedTestsCount   int          `bigquery:"failed_tests_count"`
	AffectedFilesCount int64        `bigquery:"affected_files_count"`
	AffectedFiles      []string     `bigquery:"affected_files"`
	TestResults        []testResult `bigquery:"test_results"`
}

type testResult struct {
	ResultId         string `bigquery:"result_id"`
	TestName         string `bigquery:"test_name"`
	TestId           string `bigquery:"test_id"`
	OneWeekFailCount int64  `bigquery:"one_week_fail_count"`
	OneWeekRunCount  int64  `bigquery:"one_week_run_count"`
	Failed           bool   `bigquery:"failed"`
	Filename         string `bigquery:"file_name"`
	Distance         float64
	UseDistance      bool
}

const filtersQuery = `
WITH fail_rate as (
	SELECT
		ds.test_id test_id,
		ds.variant_hash variant_hash,
		SUM(ARRAY_LENGTH(ds.patchsets_with_failures)) six_month_fail_count,
		SUM(ds.run_count) six_month_run_count,
		SUM(IF(day >= TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 31 DAY), ARRAY_LENGTH(ds.patchsets_with_failures), 0)) one_month_fail_count,
		SUM(IF(day >= TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 31 DAY), ds.run_count, 0)) one_month_run_count,
		SUM(IF(day >= TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 8 DAY), ARRAY_LENGTH(ds.patchsets_with_failures), 0)) one_week_fail_count,
		SUM(IF(day >= TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 8 DAY), ds.run_count, 0)) one_week_run_count,
	FROM
		chrome-trooper-analytics.test_results.daily_summary ds
	WHERE
		ds.day BETWEEN
			TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 181 DAY) AND
			TIMESTAMP_SUB(TIMESTAMP_TRUNC(@runDate, DAY), INTERVAL 1 DAY)
	GROUP BY ds.test_id, ds.variant_hash
),

tryjobs AS (
	SELECT
		TIMESTAMP_TRUNC(partition_time, DAY) day,
		b.id,
		ps.change,
		ps.earliest_equivalent_patchset as patchset,
		partition_time as ps_approx_timestamp,
	FROM commit-queue.chromium.attempts a, a.gerrit_changes ps, a.builds b
	WHERE
		TIMESTAMP_TRUNC(partition_time, DAY) = TIMESTAMP_TRUNC(@runDate, DAY)
),

bb_tryjobs AS (
	SELECT
		id,
		status,
		IF(JSON_EXTRACT(b.output.properties, "$.affected_files.total_count") IS NULL, 0, CAST(CAST(JSON_EXTRACT(b.output.properties, "$.affected_files.total_count") AS FLOAT64) AS INT)) affected_files_count,
		ARRAY(SELECT REGEXP_REPLACE(REPLACE(file, '"', ""), r'^src/', '//') FROM UNNEST(JSON_EXTRACT_ARRAY(b.output.properties, "$.affected_files.first_100")) file) affected_files
	FROM cr-buildbucket.chromium.builds b
	WHERE create_time BETWEEN TIMESTAMP_SUB(@runDate, INTERVAL 1 DAY) AND TIMESTAMP_ADD(@runDate, INTERVAL 1 DAY)
		AND builder.bucket = 'try'
		# Exclude experimental builders because they may fail for reasons
		# unrelated to the CL, and are not required for the CL to land.
		AND STRUCT('cq_experimental', 'true') NOT IN UNNEST(b.tags)
		AND (not @ignorePassedBuilds or b.status = "FAILURE")
),

tryjobs_with_status AS (
	SELECT t.*,
	bb.status,
	bb.affected_files,
	bb.affected_files_count
	FROM tryjobs t
	JOIN bb_tryjobs bb USING (id)
),

test_results_base AS (
	SELECT
		tr.result_id,
		tr.name test_name,
		tr.test_id,
		CAST(REGEXP_EXTRACT(exported.id, r'build-(\d+)') as INT64) as build_id,
		IF(tr.test_metadata.location.file_name IS NULL, "", REGEXP_REPLACE(tr.test_metadata.location.file_name, r'^src/', r'//'))  file_name,
		(SELECT v.value FROM tr.variant v where v.key = 'test_suite') AS test_suite,
		(SELECT v.value FROM tr.variant v where v.key = 'builder') AS builder,
		variant_hash,
		expected,
		exonerated,
		status,
		duration,
	FROM chrome-luci-data.chromium.try_test_results tr
	-- Read prev-day and next-day results too to ensure that we have ALL
	-- results of a given CQ attempt.
	WHERE partition_time BETWEEN TIMESTAMP_SUB(@runDate, INTERVAL 1 DAY) and TIMESTAMP_ADD(@runDate, INTERVAL 1 DAY)
		# Exclude third-party tests (except Web Tests) because they test code
		# which isn't in src.git.
		# As of January 2021, this excludes ~2% of test results.
		AND (
			test_metadata.location.file_name NOT LIKE '%/third_party/%'
			OR test_metadata.location.file_name LIKE '//third_party/blink/%'
		)
),

-- Group all test results by patchset, test_id and variant_hash
-- in order to analyze individual test variants in each patchset,
-- and in particular exclude flaky tests.
test_variants_per_ps AS (
	SELECT
		ANY_VALUE(result_id) result_id,
		ANY_VALUE(test_name) test_name,
		ANY_VALUE(test_suite) test_suite,
		ANY_VALUE(builder) builder,
		ANY_VALUE(file_name) file_name,
		ANY_VALUE(affected_files) affected_files,
		ANY_VALUE(affected_files_count) affected_files_count,
		test_id,
		change,
		patchset,
		variant_hash,
		ANY_VALUE(day) day,
		LOGICAL_OR(expected) AND LOGICAL_OR(NOT expected) AS flake,

		# Sometimes ResultDB table misses data. For example, if a test
		# flaked, the table might miss the pass, and it might look like the test
		# has failed. Also sometimes builds are incomplete because they
		# infra-failed or were canceled midway, and the test results do not
		# represent the whole picture. In particular, CANCELED might mean that the
		# "without patch" part didn't finish and test results were not properly
		# exonerated.
		# Thus ensure that the build has failed too.
		LOGICAL_AND(NOT expected) AND LOGICAL_AND(t.status = 'FAILURE') all_unexpected,

		ANY_VALUE(ps_approx_timestamp) AS ps_approx_timestamp,
	FROM tryjobs_with_status t
	JOIN test_results_base tr ON t.id = tr.build_id
	WHERE not exonerated  AND tr.status != 'SKIP' -- not needed for RTS purposes
	GROUP BY change, patchset, test_id, variant_hash
),

test_entries_w_stability AS (
	SELECT
		rdb.result_id,
		FORMAT("https://crrev.com/c/%d/%d", rdb.change, rdb.patchset) as change_id,
		test_name,
		rdb.variant_hash,
		rdb.test_id,
		rdb.file_name,
		affected_files,
		affected_files_count,
		fr.six_month_fail_count,
		fr.six_month_run_count,
		fr.one_month_fail_count,
		fr.one_month_run_count,
		fr.one_week_fail_count,
		fr.one_week_run_count,
		rdb.all_unexpected as failed,
	FROM
		test_variants_per_ps rdb
		LEFT JOIN fail_rate fr
		ON rdb.test_id = fr.test_id AND rdb.variant_hash = fr.variant_hash
	WHERE
		(@testSuite = "" OR rdb.test_suite = @testSuite)
		AND (@builder = "" OR rdb.builder = @builder)
		AND fr.six_month_run_count IS NOT NULL
		AND fr.six_month_run_count > 0
		# Remove passes if the option is set
		AND (NOT @onlyTestFailures OR rdb.all_unexpected)
		# Downsample the non-failures if enabled
		AND (@downSample <= 0
			OR rdb.all_unexpected
			OR MOD(FARM_FINGERPRINT(rdb.result_id), @downSample) = 0)
)

SELECT
	te.change_id,
	COUNTIF(te.failed) as failed_tests_count,
	ANY_VALUE(te.affected_files) as affected_files,
	ANY_VALUE(te.affected_files_count) as affected_files_count,
	ARRAY_AGG(STRUCT(
		te.result_id as result_id,
		te.test_name as test_name,
		te.test_id as test_id,
		te.one_week_fail_count as one_week_fail_count,
		te.one_week_run_count as one_week_run_count,
		te.failed as failed,
		te.file_name as file_name
	) LIMIT 1000) as test_results
FROM test_entries_w_stability te
GROUP BY change_id
HAVING NOT @ignorePassedBuilds OR failed_tests_count > 0
`
