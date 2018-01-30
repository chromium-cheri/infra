# Instructions for sheriff.

## Instructions for release and follow up.

1. Deploy a new version right after weekly meeting, Monday @ 10:30am PST.
2. Rerun a test flake analysis at <new version>/waterfall/list-flakes.
3. Rerun existing analysis with culprit identified by try-jobs:
  * Rerun a compile failure analysis at <new version>/waterfall/list-failures.
  * Rerun a failure analysis at <new version>/waterfall/list-failures.
4. Monitor the test runs, and if all is well set default, Monday @ 4:30pm PST.
5. Send email to chrome-findit@ about the new version.
6. After 24H, stop the last running version from pantheon.
  * Navigate to Appengine > Versions.
  * Select the previous version.
  * Click the 'stop' button.