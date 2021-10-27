# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

USE_PYTHON3 = True


def CommonChecks(input_api, output_api):
  results = []

  # Run Pylint over the files in the directory.
  pylint_checks = input_api.RunTests(
      input_api.canned_checks.GetPylint(input_api, output_api, version='2.6'))
  results.extend(pylint_checks)

  # Run Python unittests.
  unittests = input_api.canned_checks.RunUnitTestsInDirectory(
      input_api,
      output_api,
      '.', [r'^.+_test\.py$'],
      run_on_python2=False,
      skip_shebang_check=True)
  results.extend(unittests)

  return results


def CheckChangeOnUpload(input_api, output_api):
  return CommonChecks(input_api, output_api)


def CheckChangeOnCommit(input_api, output_api):
  return CommonChecks(input_api, output_api)
