# Instructions for sheriff.

1. Deploy a new version right after weekly meeting, Monday @ 10:30am.
2. Rerun a test flake analysis at <new version>/waterfall/list-flakes.
3. Rerun a compile failure analysis at <new version>/waterfall/list-failures.
4. Rerun a test failure analysis at <new version>/waterfall/list-failures.
5. Monitor the test runs, and if all is well set default, Monday @ 4:30pm.
6. Send email to chrome-findit@ about the new version.
7. After 24H, stop the last running version from pantheon.