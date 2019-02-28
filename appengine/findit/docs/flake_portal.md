# Flake Portal

[Flake portal](https://analysis.chromium.org/p/chromium/flake-portal) is the **entry point to all things flakiness-related**.
+ Use the [Flakes] page to view all on-going flakes ranked by their negative impacts.
+ Use the [Report] page to assess overall flakiness states for each crbug component.
+ Use the [Analysis](https://analysis.chromium.org/waterfall/list-flakes) page to look for flake culprits and verifie flake fixes.

Flake Portal UI: https://analysis.chromium.org/p/chromium/flake-portal

Table of contents:
+ [Flakes](#flakes)
  + [Term Definitions](#term-definitions)
  + [Workflow](#workflow)
  + [Group Similar Flaky Tests on UI](#group-similar-flaky-tests-on-UI)
  + [Rank Flaky Tests](#rank-flaky-tests)
  + [Search Flaky Tests](#search-flaky-tests)
  + [Bug Filing Criteria](#bug-filing-criteria)
+ [Report](#report)
+ [Analysis](#analysis)
+ [Contacts](#contacts)
+ [FAQ](#faq)

## Flakes
The [Flakes] Page ranks on-going flakes from CQ and CI in last 7 days by their negative impacts. Flakes with closed bugs will be archived, until new occurrences of the flakes happen.

### Term Definition
**Flaky tests**. Any test that failed nondeterministically is a flaky test. For
types of flaky tests, see below.
**Flake types**. Within [Flakes], flake types defined by the negative impact of a flaky run.
* **CQ false rejection**, a test failure that causes a build-level retry or even
causes a CL to be **incorrectly** rejected by [CQ].
* **CQ retry with patch**, a test failure that causes an additional 'retry with
patch' step.
* **CQ hidden flake**, a test failure that causes test-runner level retry.
* **CI failed step flake**, a test failure that causes a test step on a CI build failed.

### Workflow
#### For CQ flakes
1. It leverages existing data sources for CQ ([CQ_raw]), completed builds
  ([completed_builds_BETA]) and test results ([test_results]) BigQuery tables.
2. Cron jobs that execute [SQL queries] run once every 30 minutes to detect
  flaky tests and store the results.

#### For CI flakes
When a test step fails on a CI build, [Findit] runs a deflake swarming task to identify consistent test failures and flakes. The identified flakes will then show here.

#### After flakes are detected
Occurrences of the same tests are aggregated and presented in following forms:
  * Automatically [file bugs](https://bugs.chromium.org/p/chromium/issues/list?can=2&q=test-findit-detected&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified&x=m&y=releaseblock&cells=ids).
  * Show on the [Flakes] page.
  * Automatically trigger culprit analysis in [Analysis].

### Group Similar Flaky Tests on UI
the [Flakes] page groups similar flaky tests to avoid duplications, using the following criteria:
* gtests with different parameters.

 ![Example of gtests with different parameters]
* webkit_layout_tests with different queries.

 ![Example of webkit layout tests with different queries]

### Rank Flaky Tests
Detected flakes are ranked by a **unified score** by their negative impacts.

The score for CQ flakes is calculated based on impacted CLs and weights of each flake type.
The score for CI flakes is calculated based on occurrences and weights of each flake type, since CL concept is not relevant.
The weights are heuritically chosen numbers which should be proportional to the negative impact of each types.

Score = Sum(CQ flake type weight * impacted CLs) + Sum(CI flake type weight * occurrences)

![Flake Score Example]
### Search Flaky Tests
* Searching by **test name** for a specific flaky test is supported, without time limit. For example you can search for
 [external/wpt/IndexedDB/interleaved-cursors-large.html].
* Tag-based filtering for flaky tests in last past 7 days is also supported.

| Tag | Example |
|-----|---------|
| binary | [binary==content_browsertests] matches tests in steps with content_browsertests as isolate target.|
| bucket | [bucket==ci] |
| builder | [builder==win7_chromium_rel_ng] |
| component | [component==Blink>Accessibility] matches tests whose directory's [OWNERS] file has Blink>Accessibility as COMPONENT. Tests in sub-components are **not** included.|
| directory | [directory==base/] matches tests whose test files are in base/ directory.|
| gerrit_project | [gerrit_project==chromium/src] matches flaky tests that have impacted CLs in chromium/src.|
| luci_project | [luci_project==chromium] |
| master | [master==tryserver.chromium.android] |
| parent_component | [parent_component==Blink>Accessibility] matches tests whose component is Blink>Accessibility or a sub-component of Blink>Accessibility.|
| source | [source==base/hash_unittest.cc] matches tests defined in the source file base/hash_unittest.cc. |
| step | [step==content_browsertests (with patch)]|
| suite | In Findit, suite is the smallest group of tests that are defined in the same file or directory, with some special cases. <ul><li>[suite==GCMConnectionHandlerImplTest] matches gtest GCMConnectionHandlerImplTest.* </li> <li>[suite==FullscreenVideoTest] matches Java tests *.FullscreenVideoTest#test.* </li> <li>[suite==third_party/blink/web_tests/fast/events] matches Blink layout tests fast/events/* </li> <li>[suite==webgl_conformance_tests] matches Telemetry-based gpu tests gpu_tests.webgl_conformance_integration_test.* </li></ul> |
| test_type | [test_type==content_browsertests] matches tests in steps with content_browsertests as canonical step name.|
| watchlist | [watchlist==accessibility] matches tests whose source files match the accessibility watchlist in src/WATCHLISTS. |

* You may search flakes with arbitrary combination of the above supported tags. But at least one "==" filter should be included.
* The search results will only include flakes that:
  * match ALL "==" filters
  * do NOT match ANY "!=" fliters

### Bug Filing Criteria
To avoid noise, a flaky test is only reported to Monorail if all the following requirements are met:
* At least 3 unreported CQ false rejection or CQ retry with patch occurrences
 impacting different CLs within the past 24 hours. Or any unreported
 CI flake occurrences within the past 24 hours.
* Any bug can only be created or updated at most once within any 24 hours
 window.
* At most 30 bugs can be created or updated automatically within a 24 hours window.

Additionally, flaky tests could be grouped so that each group can have the same bug. Flaky tests will be grouped together if:
* They have the same test-type,
* They have failed in exactly the same builds in the past 24 hours.

## Report
The [Report] page reports weekly flakiness states of each crbug component and Chrome Browser project.

It reports the following states:
* **Flaky Tests**. Counts of different flaky tests of a component occurred in report time range.
* **Flake Bugs**. Couts of flake bugs linked to occurred flaky tests of a component.
* **New Bugs**. Couts of flake bugs linked to occurred flaky tests of a component that were newly created in report time range.
* **False Rejects**. Count of CLs with CQ build retry (retries) on a patch or an equivalent patchsets because of any occurred flaky tests of a component. Should be a sub-set of Impacted CLs.
* **Impacted CLs**. Count of CLs that have been impacted by any occurred flaky tests of a component.
* **Flake Occurrences**. Count of occurrences of all occurred flaky tests.
## Analysis
[Analysis] reruns each flaky test many times through commits backwards, until:
* Finds the commit that added the flaky test, then this commit should be the culprit.
* Finds the commit that changed the test results from consistent to flaky, then this commit should be the culprit.
* has tried too many (500) commits and still no useful findings. No culprit found.

[Analysis] takes actions on culprit:
* Automatically [file a bug](https://bugs.chromium.org/p/chromium/issues/list?can=2&q=test-findit-analyzed&colspec=ID+Pri+M+Stars+ReleaseBlock+Component+Status+Owner+Summary+OS+Modified&x=m&y=releaseblock&cells=ids) if no bug attached to the flake.
* Post a comment on the culprit's code review.
* Auto revert the culprit if the culprit added the flaky test.

## Contacts
### Reporting problems
For any breakage report and feature requests, please [file a bug].
### Mailing list
For questions and general discussions, please use [findit group].
## FAQ
### What's the difference between Flake Portal and the [Legacy Flakniness Dashboard](https://test-results.appspot.com/dashboards/flakiness_dashboard.html)?
+ Flake Portal is flake centric, use it if you have questions about **flakes**.
  + What're being flaky? How flaky are they? - Use [Flakes].
  + Why are they flaky? Has my change fixed the flaky test? - Use [Report].
  + What's the flakiness state of my component? - Use [Analysis].
+ For full test history, use the Old Flakiness Dashboard.

[Analysis]: https://findit-for-me.appspot.com/p/chromium/flake-portal/analysis
[file a bug]: https://bugs.chromium.org/p/chromium/issues/entry?components=Tools%3ETest%3EFindIt%3EFlakiness
[Findit]: https://analysis.chromium.org
[findit group]: https://groups.google.com/a/chromium.org/forum/?pli=1#!forum/findit
[Flake Score Example]: images/flake_score.png
[Flakes]: https://analysis.chromium.org/p/chromium/flake-portal/flakes
[Report]: https://findit-for-me.appspot.com/p/chromium/flake-portal/report
[external/wpt/IndexedDB/interleaved-cursors-large.html]: https://analysis.chromium.org/ranked-flakes?flake_filter=test::external/wpt/IndexedDB/interleaved-cursors-large.html
[binary==content_browsertests]: https://analysis.chromium.org/ranked-flakes?flake_filter=binary::content_browsertests
[bucket==ci]: https://analysis.chromium.org/ranked-flakes?flake_filter=bucket::ci
[builder==win7_chromium_rel_ng]: https://analysis.chromium.org/ranked-flakes?flake_filter=builder::win7_chromium_rel_ng
[component==Blink>Accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=component::Blink>Accessibility
[directory==base/]: https://analysis.chromium.org/ranked-flakes?flake_filter=directory::base/
[master==tryserver.chromium.android]: https://analysis.chromium.org/ranked-flakes?flake_filter=master::tryserver.chromium.android
[parent_component==Blink>Accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=parent_component::Blink>Accessibility
[source==base/hash_unittest.cc]: https://analysis.chromium.org/ranked-flakes?flake_filter=source::base/hash_unittest.cc
[suite==FullscreenVideoTest]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::FullscreenVideoTest
[suite==GCMConnectionHandlerImplTest]:  https://analysis.chromium.org/ranked-flakes?flake_filter=suite::GCMConnectionHandlerImplTest
[suite==third_party/blink/web_tests/fast/events]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::third_party/blink/web_tests/fast/events
[suite==webgl_conformance_tests]: https://analysis.chromium.org/ranked-flakes?flake_filter=suite::webgl_conformance_tests
[step::content_browsertests (with patch)]: https://analysis.chromium.org/ranked-flakes?flake_filter=step::content_browsertests (with patch)
[test_type==content_browsertests]: https://analysis.chromium.org/ranked-flakes?flake_filter=test_type::content_browsertests
[luci_project==chromium]: https://analysis.chromium.org/ranked-flakes?flake_filter=luci_project::chromium
[watchlist==accessibility]: https://analysis.chromium.org/ranked-flakes?flake_filter=watchlist::accessibility

