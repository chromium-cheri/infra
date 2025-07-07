# Manual Testing of `repair-duts` using shared admin lib implementation

This document summarizes the manual testing performed for the new implementation of `repair_duts` command using the admin library. The full document can be found [here](https://docs.google.com/document/d/1ZwsPXvXZTerT1F_oS8eR6WY9qsIcO9yCC6xHz4FVIc8/edit?tab=t.0#heading=h.e3k0jnuon3nx).

## Background

A shared library, `admintask`, is being developed to centralize the logic for scheduling admin tasks like autorepair. The goal is for various services, including `shivas` and Fleet Console, to utilize this library in the future.

As part of this transition, the `shivas repair-duts` command is being refactored to use the new `admintask` library. To allow for a gradual rollout and provide users with continued access to the existing implementation during the transition, a temporary `--admin-lib` flag has been introduced. When this flag is set to `true`, `shivas repair-duts` will use the new shared library implementation; otherwise, it will use the original logic.

This manual testing effort is crucial to verify the correctness and behavior of the new implementation. It involves running test cases using both the original `shivas repair-duts` command (without `--admin-lib`) and the new implementation (with `--admin-lib`) and comparing their results. This comparison helps ensure that the refactoring to use the `admintask` library has not introduced any unintended side effects or regressions compared to the established behavior of the original command.

## Circumstances for Manual Testing

Due to the difficulty in fully mocking external services (like UFS and Buildbucket) that require authentication in local unit tests, comprehensive testing of the `repair-duts` command's end-to-end functionality and interaction with these services was performed manually by building and running the `shivas` executable locally.

## Manual Test Summary

Manual testing was conducted to compare the behavior of the new implementation `repair-duts` command against the existing implementation. The tests covered various scenarios, including:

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

For each test case, the command was executed from the terminal, and the output (task URLs, error messages) was observed and recorded. Performance was measured using the `time` command. The results from both implementations were compared, and the autorepair tasks were traced afterwards to ensure full completion. Debugging was facilitated using `dlv`.

For results of the test cases, please visit the [full document](https://docs.google.com/document/d/1ZwsPXvXZTerT1F_oS8eR6WY9qsIcO9yCC6xHz4FVIc8/edit?tab=t.0#heading=h.e3k0jnuon3nx).