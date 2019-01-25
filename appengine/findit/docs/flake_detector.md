# Findit Flake Detector

Findit’s Flake Detector is a service that consumes CQ (presubmit) data , runs
analysis against it to detect flaky tests, and presents the flakes to the
end-users in multiple forms. The previous solution for this was
[Chromium-try-flakes], however, and this solution acts as a better replacement.
Flake Detector is in parity of critical features with Chromium-try-flakes, and
only supports the Chromium project as of now.

### Flake Detector UI: [https://findit-for-me.appspot.com/ranked-flakes]

Table of contents:

- [Term Definitions](#term-definitions)
- [Workflow](#workflow)
- [Rank Flaky Tests](#rank-flaky-tests)
- [Search Flakes](#search-flakes)
- [Bug Filing Criteria](#bug-filing-criteria)
- [Contacts](#contacts)
- [FAQ](#faq)

## Term Definitions
**Equivalent patchsets**. If two patchsets meet the following requirements, then
they are considered to be equivalent:
* They are associated with the same CL.
* They have no diffs on Gerrit: for example, one patch is a trivial rebase or
  commit-messsage-edit on top of the other.

**Equivalent builds**. If two builds meet the following requirements, then they
are considered equivalent:
* The patchsets that they are associated with are equivalent.
* They have the same master name and builder name.

**Flaky builds**. If two equivalent builds generate different results, one
success and one failure, then the failed one is a flaky build.

**Flaky test steps**. Any failed test step in a flaky build is a flaky step only
if it has a matching failed (retry with patch) step, otherwise it means that
either the test failures are caused by bugs on tip of tree or they're not the
culprits that caused the build to fail.

**Flaky tests**. Any test that failed nondeterministically is a flaky test. For
types of flaky tests, see below.

**Flake types**. Within Flake Detector, there are several flake types defined by
the negative impact of a flaky run.
* **cq false rejection**, a test failure that causes a build-level retry or even
 causes a CL to be **incorrectly** rejected by [CQ].
* **cq retry with patch**, a test failure that causes an additional 'retry with
patch' step.
* **cq hidden flake**, a test failure that causes test-runner level retry.

## Workflow
1. It leverages existing data sources for CQ ([cq_raw]), completed builds
   ([completed_builds_BETA]) and test results ([test_results]) BigQuery tables.
2. It runs cron jobs that execute [SQL queries] once every 10 minutes to detect
   flaky tests and store the results.
3. It analyzes the results by aggregating occurrences of the same tests and
   present them in following forms:
   * Automatically [file bugs].
   * [Ranked flaky tests].
   * Trigger culprit analysis using [Flake Analyzer] service.

## Rank Flaky Tests
Detected flakes are ranked by a **unified score** which measures their negative
impacts.

The score is calculated based on occurrences and weights of each flake type.
The weights are proportional to the negative impact of flake types heuristically.

 ![Flake Score Example]

## Search Flakes
* Flake Detector supports searching by **test name** for a specific flaky test
 without time limit. For example you can search for
  [external/wpt/IndexedDB/interleaved-cursors-large.html].
* Flake Detector also supports searching by several **tags** for flaky tests
 with matching tags that have occurred in the past week.

| Tag | Example |
|-----|---------|
| suite | In Findit, suite is the smallest group of tests that are defined in the same file or directory, with some special cases. <ul><li>[suite::GCMConnectionHandlerImplTest] matches gtest GCMConnectionHandlerImplTest.* </li> <li>[suite::FullscreenVideoTest] matches Java tests *.FullscreenVideoTest#test.* </li> <li>[suite::third_party/blink/web_tests/fast/events] matches Blink layout tests fast/events/* </li> <li>[suite::webgl_conformance_tests] matches Telemetry-based gpu tests gpu_tests.webgl_conformance_integration_test.* </li></ul> |
| step | [step::content_browsertests (with patch)]|
| test_type | [test_type::content_browsertests] matches tests in steps with content_browsertests as canonical step name.|
| binary | [binary::content_browsertests] matches tests in steps with content_browsertests as isolate target.|
| builder | [builder::win7_chromium_rel_ng] |
| master | [master::tryserver.chromium.android] |
| bucket | [bucket::try] |
| luci_project | [luci_project::chromium] |
| source | [source::base/hash_unittest.cc] matches tests defined in the source file base/hash_unittest.cc. |
| directory | [directory::base/] matches tests whose test files are in base/ directory.|
| component | [component::Blink>Accessibility] matches tests whose directory's [OWNERS] file has Blink>Accessibility as COMPONENT. Tests in sub-components are **not** included.|
| parent_component | [parent_component::Blink>Accessibility] matches tests whose component is Blink>Accessibility or a sub-component of Blink>Accessibility.|
| watchlist | [watchlist::accessibility] matches tests whose source files match the accessibility watchlist in src/WATCHLISTS. |
| gerrit_project | [gerrit_project::chromium/src] matches flaky tests that have impacted CLs in chromium/src.|

* You may search flakes with arbitrary combination of the above supported tags:
  * All tags could be combined with "@"
  * Any tag turns from a positive filter to a negative filter if it is prefixed with "-".
  * At least one positive filter should be included.

* The search results will only include flakes that:
  * match ALL positive filters
  * do NOT match ANY negative fliters

## Group Similar Flaky Tests
When Flake Detector presents flaky tests to end-users, similar flaky tests are
grouped together to avoid duplications, and it uses the following criteria:
* gtests with different parameters.

  ![Example of gtests with different parameters]
* webkit_layout_tests with different queries.

  ![Example of webkit layout tests with different queries]

## Bug Filing Criteria
To avoid being noisy, a flaky test is only reported to Monorail if all the
following requirements are met:
* At least 3 unreported cq false rejection or cq retry with patch occurrences
  that are associated with different CLs within the past 24 hours. Or at least
  20 unreported cq flake occurrences of all types with different CLs within the
  past 24 hours.
* Any bug can only be created or updated at most once within any 24 hours
  window.
* At most 30 bugs can be created or updated within any 24 hours window.

Additionally, Flake Detector also group flakes and file one bug for each flake
group. Flakes will be grouped together if:
* They have the same suite name
* They have failed in exactly the same builds in the past 24 hours.

## Contacts

### Reporting problems
For any breakage report and feature requests, please [file a bug].

### Mailing list
For questions and general discussions, please use [findit group].

## FAQ

### Why deprecate Chromium-try-flake?
There are mainly 3 reasons:
1. The API of the underlying key service ([Chromium-cq-status]) is going to be
   deprecated. [crbug.com/859430]
2. Chromium-try-flakes itself is hard to maintain now, and the Findit Flake
   Detector is a much cleaner solution and will be actively maintained and
   supported by Findit team.
3. Findit team plans to integrate Flake Detector and [Flake Analyzer] more
   closely with each other.

### What’s new in Flake Detector comparing to Chromium-try-flakes?
* Flaky tests with similar step names and test names are merged together for
  better bug management. For example, same binary run with different command
  line arguments, gtests with different parameters and webkit_layout_tests with
  different queries.
* Flaky tests are ranked by number of total occurrences to highlight the top
  flaky ones.
* List of occurrences for a flaky tests are grouped by builders for better
  visualization.

### Does Flake Detector support projects other than Chromium?
Because Flake Detector relies on ‘without patch’ steps in the recipe to
differentiate a flake failure from a consistent failure caused by a bug in tip
of tree, it currently only supports projects that use chromium_trybot recipe.

Supports for projects that don’t use chromium_trybot recipe could be added
later, please follow [crbug.com/840831].

[CQ]: https://chrome-internal.googlesource.com/infra/infra_internal/+/master/infra_internal/services/cq/README.md
[https://findit-for-me.appspot.com/ranked-flakes]: https://findit-for-me.appspot.com/ranked-flakes
[Chromium-try-flakes]: https://chromium-try-flakes.appspot.com/
[cq_raw]: https://bigquery.cloud.google.com/table/chrome-infra-events:raw_events.cq
[completed_builds_BETA]: https://bigquery.cloud.google.com/table/cr-buildbucket:builds.completed_BETA?tab=details
[test_results]: https://bigquery.cloud.google.com/table/test-results-hrd:events.test_results
[SQL queries]: https://cs.chromium.org/chromium/infra/appengine/findit/services/flake_detection/
[file bugs]: https://bugs.chromium.org/p/chromium/issues/list?can=2&q=test-findit-detected&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified&x=m&y=releaseblock&cells=ids
[Ranked flaky tests]: https://findit-for-me.appspot.com/ranked-flakes
[Flake Analyzer]: https://findit-for-me.appspot.com/waterfall/list-flakes
[Example of gtests with different parameters]: images/gtests_with_different_parameters.png
[Example of webkit layout tests with different queries]: images/webkit_layout_tests_with_different_queries.png
[file a bug]: https://bugs.chromium.org/p/chromium/issues/entry?components=Tools%3ETest%3EFindIt%3EFlakiness
[findit group]: https://groups.google.com/a/chromium.org/forum/?pli=1#!forum/findit
[Chromium-cq-status]: http://chromium-cq-status.appspot.com/
[crbug.com/859430]: https://crbug.com/859430
[crbug.com/840831]: https://crbug.com/840831
[Flake Score Example]: images/flake_score.png
[OWNERS]: https://cs.chromium.org/chromium/src/third_party/blink/renderer/modules/accessibility/OWNERS?q=COMPONENT
[external/wpt/IndexedDB/interleaved-cursors-large.html]: https://analysis.chromium.org/ranked-flakes?flake_filter=external/wpt/IndexedDB/interleaved-cursors-large.html
[suite::GCMConnectionHandlerImplTest]:  https://analysis.chromium.org/ranked-flakes?flake_filter=suite::GCMConnectionHandlerImplTest
[suite::FullscreenVideoTest]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::FullscreenVideoTest
[suite::third_party/blink/web_tests/fast/events]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::third_party/blink/web_tests/fast/events
[suite::webgl_conformance_tests]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::webgl_conformance_tests
[step::content_browsertests (with patch)]: https://analysis.chromium.org/ranked-flakes?flake_filter=step::content_browsertests (with patch)
[test_type::content_browsertests]: https://analysis.chromium.org/ranked-flakes?flake_filter=test_type::content_browsertests
[binary::content_browsertests]: https://analysis.chromium.org/ranked-flakes?flake_filter=binary::content_browsertests
[builder::win7_chromium_rel_ng]: https://analysis.chromium.org/ranked-flakes?flake_filter=builder::win7_chromium_rel_ng
[master::tryserver.chromium.android]: https://analysis.chromium.org/ranked-flakes?flake_filter=master::tryserver.chromium.android
[bucket::try]: https://analysis.chromium.org/ranked-flakes?flake_filter=bucket::try
[luci_project::chromium]: https://analysis.chromium.org/ranked-flakes?flake_filter=luci_project::chromium
[directory::base/]: https://analysis.chromium.org/ranked-flakes?flake_filter=directory::base/
[component::Blink>Accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=component::Blink>Accessibility
[parent_component::Blink>Accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=parent_component::Blink>Accessibility
[watchlist::accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=watchlist::accessibility
[source::base/hash_unittest.cc]: https://analysis.chromium.org/ranked-flakes?flake_filter=source::base/hash_unittest.cc
[gerrit_project::chromium/src]: https://analysis.chromium.org/ranked-flakes?flake_filter=gerrit_project::chromium/src