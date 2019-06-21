# Autotest results parser.

[TOC]

This binary is used by skylab_swarming_worker and skylab_test_runner to extract
test results from the test result summary file (status.log) and the exit code
file (.autoserv_execute) created by the autotest harness inside the results
directory. The parsing is a simpler version of the one done by tko/parse.
