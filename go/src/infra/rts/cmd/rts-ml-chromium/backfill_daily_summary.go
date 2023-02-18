// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"infra/rts/internal/chromium"
	"net/http"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/flag"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
)

func cmdBackfillDailySummary(authOpt *auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `backfill-daily-summary -from <date> -to <date>`,
		ShortDesc: "Generate features and labels for ML model",
		LongDesc: text.Doc(`
			Backfills the daily summary table. This table includes the stability
			determined by previous days in the same table and so needs to be
			run sequentially. This should only be run when the table needs to
			be regenerated

			Flags -from -to are required.
		`),
		CommandRun: func() subcommands.CommandRun {
			r := &backfillDailySummaryRun{}
			r.authOpt = authOpt
			r.Flags.Var(flag.Date(&r.startDate), "from", text.Doc(`
				Fetch results starting on this day. Stability information will
				be gathered based on this day.
				format: yyyy-mm-dd
			`))
			r.Flags.Var(flag.Date(&r.endDate), "to", text.Doc(`
				Fetch results up to this date. By default only the start-day
				will be gathered
				format: yyyy-mm-dd
			`))
			return r
		},
	}
}

type backfillDailySummaryRun struct {
	baseCommandRun

	startDate time.Time
	endDate   time.Time

	authOpt       *auth.Options
	authenticator *auth.Authenticator
	http          *http.Client
}

func (r *backfillDailySummaryRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := r.ValidateFlags(); err != nil {
		return r.done(err)
	}

	ctx := cli.GetContext(a, r, env)

	bqClient, err := chromium.NewBQClient(ctx, auth.NewAuthenticator(ctx, auth.InteractiveLogin, *r.authOpt))
	if err != nil {
		return r.done(errors.Annotate(err, "failed to create BigQuery client").Err())
	}

	day := r.startDate
	for !day.After(r.endDate) {
		err = r.summarize(ctx, bqClient, day)
		if err != nil {
			return r.done(errors.Annotate(err, "to summarize day %s", day).Err())
		}
		day = day.AddDate(0, 0, 1)
	}
	return 0
}

func (r *backfillDailySummaryRun) ValidateFlags() error {
	switch {
	case r.startDate.IsZero():
		return errors.New("-from is required")
	case r.endDate.IsZero():
		return errors.New("-to is required")
	case r.endDate.Before(r.startDate):
		return errors.New("-to must be after -from")
	default:
		return nil
	}
}

func (r *backfillDailySummaryRun) summarize(ctx context.Context, bqClient *bigquery.Client, day time.Time) error {
	q := bqClient.Query(dailySummaryQuery)
	q.Parameters = []bigquery.QueryParameter{
		// run_date is the day of the query, summarizing the previous day
		{Name: "run_date", Value: day},
	}

	_, err := q.Read(ctx)
	return err
}

const dailySummaryQuery = `
-- Creates daily summaries of test runs
DECLARE run_day TIMESTAMP DEFAULT TIMESTAMP_TRUNC(TIMESTAMP_SUB(@run_date, INTERVAL 1 DAY), DAY);

INSERT INTO chrome-trooper-analytics.test_results.daily_summary_temp
WITH
	tryjobs AS (
		SELECT
			DATE(partition_time) day,
			b.id,
			ps.change,
			ps.earliest_equivalent_patchset as patchset,
			partition_time as ps_approx_timestamp,
		FROM commit-queue.chromium.attempts a, a.gerrit_changes ps, a.builds b
		WHERE TIMESTAMP_TRUNC(partition_time, DAY) = run_day
	),

	bb_tryjobs AS (
		SELECT id, status
		FROM cr-buildbucket.chromium.builds b
		WHERE TIMESTAMP_TRUNC(create_time, DAY) BETWEEN TIMESTAMP_SUB(run_day, INTERVAL 1 DAY) AND TIMESTAMP_ADD(run_day, INTERVAL 1 DAY)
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
			STRUCT(
				test_id AS id,
				ARRAY(SELECT FORMAT("%s:%s", key, value) kv FROM UNNEST(variant) ORDER BY kv) as variant,
				test_metadata.location.file_name as fileName
			) as testVariant,
			variant_hash,
			tr.test_metadata.name test_name,
			expected,
			exonerated,
			status,
			duration,
		FROM chrome-luci-data.chromium.try_test_results tr
		-- Read prev-day and next-day results too to ensure that we have ALL
		-- results of a given CQ attempt.
		WHERE TIMESTAMP_TRUNC(partition_time, DAY) BETWEEN TIMESTAMP_SUB(run_day, INTERVAL 1 DAY) and TIMESTAMP_ADD(run_day, INTERVAL 1 DAY)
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
			change,
			patchset,
			testVariant.id AS test_id,
			variant_hash,
			ANY_VALUE(tr.test_name) test_name,
			ANY_VALUE(day) day,
			ANY_VALUE(testVariant) as testVariant,
			LOGICAL_OR(expected) AND LOGICAL_OR(NOT expected) AS flake,
			COUNT(*) run_count,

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
		GROUP BY change, patchset, test_id, variant_hash
	)

	-- Find all true test failures, without flakes.
	SELECT
		test_id,
		ANY_VALUE(test_name) test_name,
		variant_hash,
		day,
		ANY_VALUE(testVariant) AS testVariant,
		ARRAY_AGG(
			IF(all_unexpected, STRUCT(change, patchset, ps_approx_timestamp), NULL)
			IGNORE NULLS
		) AS patchsets_with_failures,
		COUNT(*) patchset_count,
		SUM(run_count) run_count,
		COUNT(DISTINCT IF(flake, change, NULL)) flake_count,
		(
		# Aggregate the daily summary leading up to the day in the outer query
		SELECT AS STRUCT
			IFNULL(SUM(ARRAY_LENGTH(ds.patchsets_with_failures)), 0) AS six_month_fail_count,
			IFNULL(SUM(ds.run_count), 0) AS six_month_run_count,
			IFNULL(SUM(
				IF(ds.day > TIMESTAMP_SUB(ps.day, INTERVAL 30 DAY),
				ARRAY_LENGTH(ds.patchsets_with_failures),
				0)), 0) AS one_month_fail_count,
			IFNULL(SUM(
				IF(ds.day > TIMESTAMP_SUB(ps.day, INTERVAL 30 DAY),
				ds.run_count,
				0)), 0) AS one_month_run_count,
			IFNULL(SUM(
				IF(ds.day > TIMESTAMP_SUB(ps.day, INTERVAL 7 DAY),
				ARRAY_LENGTH(ds.patchsets_with_failures),
				0)), 0) AS one_week_fail_count,
			IFNULL(SUM(
				IF(ds.day > TIMESTAMP_SUB(ps.day, INTERVAL 7 DAY),
				ds.run_count,
				0)), 0) AS one_week_run_count,
		FROM chrome-trooper-analytics.test_results.daily_summary_temp ds
		WHERE
			day BETWEEN
				TIMESTAMP_SUB(ps.day, INTERVAL 180 DAY) AND ps.day
			AND ds.variant_hash = ps.variant_hash
			AND ds.test_id = ps.test_id
		) as stability,
	FROM test_variants_per_ps ps
	GROUP BY test_id, variant_hash, day
`
