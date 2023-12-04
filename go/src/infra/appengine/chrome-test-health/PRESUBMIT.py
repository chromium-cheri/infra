# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

PRESUBMIT_VERSION = '2.0.0'


def CheckMakeBuilds(input_api, output_api):
  if input_api.dry_run:
    print('Running "make build" ...')
    input_api.subprocess.check_output(['make', 'build'])
  return []
