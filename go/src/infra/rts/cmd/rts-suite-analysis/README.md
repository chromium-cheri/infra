# RTS suite analysis CLI

This CLI makes use of the evaluation built into the RTS framework to analyze
the expected results of removing a specific test suite from a specific builder.

1. Fetch a sample of rejections, e.g. for the previous month of all builders:
   ```bash
   go run ./cmd/rts-suite-analysis fetch-rejections \
     -from 2022-08-01 -to 2021-09-01 \
     -out samples.rej
   ```
1. Fetch a sample of test durations, e.g. for for the past week of all builders.
   ```bash
   go run ./cmd/rts-suite-analysis fetch-durations \
     -from 2022-08-25 -to 2021-09-01 \
     -out samples.dur
   ```
1. Run the analysis on the rejections and durations, note the safety/efficiency:
   ```bash
   go run ./cmd/rts-suite-analysis analyze \
     -rejections samples.rej \
     -durations samples.dur \
     -builder browser_tests \
     -testSuite linux_chromium_asan_rel_ng
   ```

Rejection and duration data can take a long time to collect but are reuseable
for testing different builder/test suite combinations and only the last step
needs to be repeated for different tests.
