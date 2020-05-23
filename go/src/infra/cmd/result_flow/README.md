# Result Flow recipe step implementations.

This binary's subcommands transform the ChromeOS Test Platform implementation output to Skylab
test result in a user friendly format and insert them into Bigquery.

Result Flow has below subcommands for different Recipes at different stages:

## `publish`
Executed twice in cros_test_platform Recipe, `publish` pushes a CTP build ID and its final
status to Pub/Sub:
- preprocess: notify the subscriber that a new CTP build was kicked off, and its metadata is ready.
- postprocess: notify the subscriber to update CTP build's status.

## `ctp_preprocess`
Run in Result Flow Recipe, `ctp_preprocess` pull a set of CTP Build IDs from the Pub/Sub topic that
CTP preprocess is reporting. It calls Buildbucket API to get the CTP's metadata, transforms to
`test_platform/analyticsTestPlanRun` and uploads to Bigquery.

## `ctp_postprocess`
Run in Result Flow Recipe, `ctp_postprocess` subscribes the Pub/Sub topic for CTP Postprocess. It
updates CTP build's final status for the record created by `ctp_preprocess`.

## `test_runner`
Run in Result Flow Recipe, `test_runner` catches the test runner build ID from the Test Runner Pub/Sub
topic. Via Buildbucket's GetBuild call, it collects the test runner output, transforms them into
`test_platform/analytics/[TestRun|TestCaseResult]`, and inserts to Bigquery.
