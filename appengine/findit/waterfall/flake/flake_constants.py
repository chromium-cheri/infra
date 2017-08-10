# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Constants used for flake analysis."""

# Value to indicate a test does not exist at a build number or commit position.
PASS_RATE_TEST_NOT_FOUND = -1

# Constants for triggering flake analysis for a build number.

# Default swarming task length, two hours.
DEFAULT_TIMEOUT_PER_SWARMING_TASK_SECONDS = 60 * 60

# Cushion multiplier for test setup/teardown.
SWARMING_TASK_CUSHION_MULTIPLIER = 1.25

# Default test length, two minutes.
DEFAULT_TIMEOUT_PER_TEST_SECONDS = 60 * 2

# Number of iterations executed per swarming task. This is derived
# through the default length for a swarming task being one our
# and the default length of a test being two minutes.
DEFAULT_ITERATIONS_PER_TASK = (DEFAULT_TIMEOUT_PER_TEST_SECONDS /
                               DEFAULT_TIMEOUT_PER_SWARMING_TASK_SECONDS)

# Sample size to find out the average test length.
DEFAULT_DATA_POINT_SAMPLE_SIZE = 5
