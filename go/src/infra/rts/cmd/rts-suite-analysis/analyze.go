// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	luciflag "go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type analyzeCommandRun struct {
	subcommands.CommandRunBase
	authOpt       *auth.Options
	authenticator *auth.Authenticator
	http          *http.Client
	client        *bigquery.Client

	builder             string
	testSuite           string
	testSuiteFile       string
	testIdFile          string
	startTime           time.Time
	endTime             time.Time
	minCLFlakes         int
	failedVariantsLimit int
}

func cmdAnalyze(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `analyze -rejections <path> -durations <path> -builder <name> -testSuite <name> [-testSuiteFile <path>] [-testIdFile <path>]`,
		ShortDesc: "Prints the expected recall and savings with the provided test id file/test suite/builder combination removed",
		LongDesc:  "Prints the expected recall and savings with the provided test id file/test suite/builder combination removed",
		CommandRun: func() subcommands.CommandRun {
			r := &analyzeCommandRun{authOpt: authOpt}
			r.Flags.Var(luciflag.Date(&r.startTime), "from", "Fetch results starting from this date; format: 2020-01-15")
			r.Flags.Var(luciflag.Date(&r.endTime), "to", "Fetch results until this date; format: 2020-01-15")
			r.Flags.StringVar(&r.builder, "builder", "", "Builder running the testSuite to exclude from tests")
			r.Flags.StringVar(&r.testSuite, "testSuite", "", "Test suite of the builder to exclude from tests")
			r.Flags.StringVar(&r.testSuiteFile, "testSuiteFile", "", "A file containing builder and suites separated by a colon : that should also be excluded")
			r.Flags.StringVar(&r.testIdFile, "testIdFile", "", "Test id file to exclude from tests")
			r.Flags.IntVar(&r.minCLFlakes, "min-cl-flakes", 5, text.Doc(`
				In order to conlude that a test variant is flaky and exclude it from analysis,
				it must have mixed results in <min-cl-flakes> unique CLs.
			`))
			r.Flags.IntVar(&r.failedVariantsLimit, "failed-variants-limit", 100000, text.Doc(`
				The number of failed test variants in a patchset we truncate to.
				This config helps prevent row size overflows in the rejections query.
			`))
			return r
		},
	}
}

func (r *analyzeCommandRun) validateFlags() error {
	switch {
	case r.builder == "":
		return errors.New("-builder is required")
	case r.testSuite == "":
		return errors.New("-testSuite is required")
	default:
		return nil
	}
}

func (r *analyzeCommandRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, r, env)

	r.authenticator = auth.NewAuthenticator(ctx, auth.InteractiveLogin, *r.authOpt)
	var err error
	r.http, err = r.authenticator.Client()

	if err := r.validateFlags(); err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	r.client, err = NewBQClient(ctx, r.authenticator)
	if err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	// Collect rejections
	table, err := r.collectRejections(ctx)
	if err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	err = r.eval(ctx, table)
	if err != nil {
		logging.Infof(ctx, err.Error())
		return 1
	}

	return 0
}

func (r *analyzeCommandRun) collectRejections(ctx context.Context) (*bigquery.Table, error) {
	return r.runQuery(ctx, fetchRejectionsQuery, []bigquery.QueryParameter{
		{Name: "startTime", Value: r.startTime},
		{Name: "endTime", Value: r.endTime},
		{Name: "failedVariantsLimit", Value: r.failedVariantsLimit},
		{Name: "minCLFlakes", Value: r.minCLFlakes},
	})
}

func loadTestIds(fileName string) (map[string]bool, error) {
	if fileName == "" {
		return nil, nil
	}

	f, err := os.Open(fileName)
	if err != nil {
		return nil, errors.New("failed to load test id file.")
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	testIds := map[string]bool{}

	// Read through test Id until an EOF is encountered.
	for sc.Scan() {
		testIds[sc.Text()] = true
	}

	return testIds, nil
}

func loadTestSuiteFile(fileName string) (map[string]bool, error) {
	if fileName == "" {
		return nil, nil
	}

	f, err := os.Open(fileName)
	if err != nil {
		return nil, errors.New("failed to load builder test suite file.")
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	builderTestSuites := map[string]bool{}

	// Read through test Id until an EOF is encountered.
	for sc.Scan() {
		builderTestSuites[sc.Text()] = true
	}

	return builderTestSuites, nil
}

func getBuilderSuiteString(list []string) string {
	builder := ""
	testSuite := ""
	for _, b := range list {
		if strings.HasPrefix(b, "builder:") {
			builder = b[len("builder:"):]
		}
		if strings.HasPrefix(b, "test_suite:") {
			testSuite = b[len("test_suite:"):]
		}
	}
	if builder == "" || testSuite == "" {
		return ""
	}
	return builder + ":" + testSuite
}

func NewBQClient(ctx context.Context, auth *auth.Authenticator) (*bigquery.Client, error) {
	http, err := auth.Client()
	if err != nil {
		return nil, err
	}
	return bigquery.NewClient(ctx, "chrome-rts", option.WithHTTPClient(http))
}

func waitForSuccess(ctx context.Context, job *bigquery.Job) error {
	st, err := job.Wait(ctx)
	if err != nil {
		return err
	}
	return st.Err()
}

// runQuery runs the query and returns the table with results.
func (r *analyzeCommandRun) runQuery(ctx context.Context, sql string, params []bigquery.QueryParameter) (*bigquery.Table, error) {
	q := r.client.Query(sql)
	q.Parameters = params

	// Run the query.

	job, err := q.Run(ctx)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "BigQuery job: https://console.cloud.google.com/bigquery?project=chrome-rts&page=queryresults&j=bq:US:%s", job.ID())
	if err := waitForSuccess(ctx, job); err != nil {
		return nil, err
	}

	cfg, err := job.Config()
	if err != nil {
		return nil, err
	}
	return cfg.(*bigquery.QueryConfig).Dst, nil
}

// runQuery runs the query and returns the table with results.
func (r *analyzeCommandRun) readQuery(ctx context.Context, sql string, params []bigquery.QueryParameter) (*bigquery.RowIterator, error) {
	q := r.client.Query(sql)
	q.Parameters = params

	job, err := q.Run(ctx)
	if err != nil {
		return nil, err
	}
	it, err := job.Read(ctx)
	if err != nil {
		return nil, err
	}

	return it, nil
}

func (r *analyzeCommandRun) eval(ctx context.Context, table *bigquery.Table) error {

	var builderSuites []string
	if r.builder != "" && r.testSuite != "" {
		builderSuites = []string{r.builder + ":" + r.testSuite}
	}

	replacements := []string{
		"{table}", "chrome-rts." + table.DatasetID + "." + table.TableID,
	}
	replacer := strings.NewReplacer(replacements...)
	it, err := r.readQuery(ctx, replacer.Replace(evalQuery), []bigquery.QueryParameter{
		{Name: "builder_suites", Value: builderSuites},
	})
	if err != nil {
		return err
	}

	type recall struct {
		Recall           float64  `bigquery:"recall"`
		RejectionCount   int64    `bigquery:"rejection_count"`
		CaughtRejections int64    `bigquery:"caught_rejections"`
		MissedFailures   int64    `bigquery:"missed_failures"`
		MissedPatchsets  []string `bigquery:"missed_patchsets"`
	}

	row := &recall{}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Read the next row.
		err = it.Next(row)
		if err == iterator.Done {
			return nil
		} else if err != nil {
			return err
		}
		logging.Infof(ctx, "Recall: %f", row.Recall)
		logging.Infof(ctx, "Missed Patchsets:")
		for i := 0; i < len(row.MissedPatchsets); i++ {
			logging.Infof(ctx, "\t%f", row.MissedPatchsets[i])
		}
	}
}

const fetchRejectionsQuery = `
WITH
	tryjobs AS (
		SELECT
			b.id,
			b.critical,
			ps.change,
			ps.earliest_equivalent_patchset as patchset,
			partition_time as ps_approx_timestamp,
		FROM commit-queue.chromium.attempts a, a.gerrit_changes ps, a.builds b
		WHERE partition_time BETWEEN @startTime AND @endTime
	),

	bb_tryjobs AS (
		SELECT id, status
		FROM cr-buildbucket.chromium.builds b
		WHERE create_time BETWEEN TIMESTAMP_SUB(@startTime, INTERVAL 1 DAY) AND TIMESTAMP_ADD(@endTime, INTERVAL 1 DAY)
			AND builder.bucket = 'try'
			# Exclude experimental builders because they may fail for reasons
			# unrelated to the CL, and are not required for the CL to land.
			AND STRUCT('cq_experimental', 'true') NOT IN UNNEST(b.tags)
	),

	tryjobs_with_status AS (
		SELECT t.*, bb.status
		FROM tryjobs t
		JOIN bb_tryjobs bb USING (id)
	),

	test_results_base AS (
		SELECT
			CAST(REGEXP_EXTRACT(exported.id, r'build-(\d+)') as INT64) as build_id,
			# This struct corresponds to TestVariant protojson message.
			test_id,
			IFNULL((SELECT v.value FROM UNNEST(variant) as v WHERE v.key = 'builder' LIMIT 1), "Unknown") as builder,
			IFNULL((SELECT v.value FROM UNNEST(variant) as v WHERE v.key = 'test_suite' LIMIT 1), "Unknown") as test_suite,
			variant_hash,
			expected,
			exonerated,
			status,
			duration,
		FROM chrome-luci-data.chromium.try_test_results tr
		-- Read prev-day and next-day results too to ensure that we have ALL
		-- results of a given CQ attempt.
		WHERE partition_time BETWEEN TIMESTAMP_SUB(@startTime, INTERVAL 1 DAY) and TIMESTAMP_ADD(@endTime, INTERVAL 1 DAY)
	),

	-- Group all test results by patchset, test_id and variant_hash
	-- in order to analyze individual test variants in each patchset,
	-- and in particular exclude flaky tests.
	test_variants_per_ps AS (
		SELECT
			change,
			patchset,
			test_id,
			builder,
			test_suite,
			variant_hash,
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
		WHERE not exonerated  AND tr.status != 'SKIP'  -- not needed for RTS purposes
			AND t.critical
		GROUP BY change, patchset, test_id, variant_hash, builder, test_suite

		# Exclude all-expected results early on.
		HAVING NOT LOGICAL_AND(expected)
	),

	-- Find all true test failures, without flakes.
	failed_test_variants AS (
		SELECT
			test_id,
			variant_hash,
			ARRAY_AGG(
				IF(all_unexpected, STRUCT(change, patchset, ps_approx_timestamp), NULL)
				IGNORE NULLS
			) AS patchsets_with_failures,
		FROM test_variants_per_ps
		GROUP BY test_id, variant_hash
		# Exclude test variants where flakiness was observed in @minCLFlakes CLs
		# (not patchsets) or more.
		HAVING COUNT(DISTINCT IF(flake, change, NULL)) < @minCLFlakes
	)

-- Join all tables and produce rows in the Rejection protojson format.
SELECT
	change,
	patchset,
	ARRAY_AGG(STRUCT(test_id, builder, test_suite) LIMIT @failedVariantsLimit) as testVariants
FROM test_variants_per_ps
GROUP BY change, patchset
`

const evalQuery = `
WITH
caught_failure_counts AS (
  SELECT
    patchset,
    change,
    (
      SELECT COUNT(*) 
      FROM UNNEST(testVariants) variant 
      WHERE
        variant.builder IS NULL OR variant.test_suite IS NULL or variant.builder || ":" || variant.test_suite NOT IN UNNEST(@builder_suites)
        ) as caught_failures,
  FROM {table} ps_rej
)
SELECT
  IF(COUNT(*) = 0, 0, COUNTIF(caught_failures > 0) / COUNT(*)) as recall,
  COUNT(*) as rejection_count,
  COUNTIF(caught_failures > 0) caught_rejections,
  COUNTIF(caught_failures = 0) missed_failures,
  ARRAY_AGG(IF(caught_failures = 0, FORMAT('https://chromium-review.googlesource.com/c/chromium/src/+/%d/%d?checksPatchset=%d&tab=checks', change, patchset, patchset), NULL) IGNORE NULLS) as missed_patchsets
FROM caught_failure_counts
`
