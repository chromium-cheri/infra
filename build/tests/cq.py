# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Test cq.cipd package by running CQ unit tests from there."""

import os
import subprocess
import sys


def main():
  if 0 != subprocess.call(
      ['python', 'test.py', 'test', 'infra/services/cq', '--no-coverage'],
      executable=sys.executable,
      cwd=os.path.join(os.getcwd(), 'infra')):
    return 1
  # Test that CQ is able to report its version based on CIPD_VERSION file.
  try:
    out = subprocess.check_output(
        ['python', 'run.py', 'infra.services.cq', 'version'],
        executable=sys.executable,
        cwd=os.path.join(os.getcwd(), 'infra'))
    if 'more info' in out:
      sys.stdout.write(out)
      return 0
    sys.stderr.write('bad version output=%s\n' % (e.output,))
  except subprocess.CalledProcessError as e:
    sys.stderr.write('bad code=%d output=%s\n' % (e.returncode, e.output))
  return 1


if __name__ == '__main__':
  sys.exit(main())
