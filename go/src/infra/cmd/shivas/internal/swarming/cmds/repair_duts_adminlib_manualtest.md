# Manual Testing of `shivas repair-duts-admin-lib`

This document summarizes the manual testing performed for the new `shivas repair-duts-admin-lib` command. The full document can be found [here](https://docs.google.com/document/d/1ZwsPXvXZTerT1F_oS8eR6WY9qsIcO9yCC6xHz4FVIc8/edit?tab=t.0#heading=h.e3k0jnuon3nx).

## Circumstances for Manual Testing

Due to the difficulty in fully mocking external services (like UFS and Buildbucket) that require authentication in local unit tests, comprehensive testing of the `repair-duts-admin-lib` command's end-to-end functionality and interaction with these services was performed manually by building and running the `shivas` executable locally.

## Manual Test Summary

Manual testing was conducted to compare the behavior of the new `repair-duts-admin-lib` command against the existing `repair-duts` command. The tests covered various scenarios, including:

*   **Error Handling:**
    *   Running the command with no DUT hostnames provided.
    *   Running the command without proper authentication setup.
*   **Basic Functionality:**
    *   Scheduling repair tasks for a single valid DUT hostname with default flags.
    *   Scheduling repair tasks for multiple valid DUT hostnames with default flags.
*   **Flag Testing:**
    *   Using the `--verify` flag to schedule verify tasks.
    *   Using the `--deep` flag to schedule deep-recovery tasks.
    *   Using the `--latest` flag.
    *   Specifying a custom `--bucket`.
    *   Specifying a custom `--builder`.
    *   Combining `--verify` and `--deep` flags.
*   **Edge Cases:**
    *   Handling invalid or non-existent DUT hostnames.
*   **Performance:**
    *   Measuring execution time for single and multiple DUTs.

The tests aimed to verify correct task scheduling in Buildbucket (checking output URLs) and identify any functional differences or regressions compared to the existing command.

## Testing Method

The manual testing was performed using a locally built `shivas` executable. The test environment was configured to point to the development UFS environment and required a working local authentication setup to interact with Buildbucket and UFS.

For each test case, the command was executed from the terminal, and the output (task URLs, error messages) was observed and recorded. Performance was measured using the `time` command. The results from `repair-duts-admin-lib` were compared against those from `repair-duts`. Debugging was facilitated using `dlv`.

For results of the test cases, please visit the [full document](https://docs.google.com/document/d/1ZwsPXvXZTerT1F_oS8eR6WY9qsIcO9yCC6xHz4FVIc8/edit?tab=t.0#heading=h.e3k0jnuon3nx).