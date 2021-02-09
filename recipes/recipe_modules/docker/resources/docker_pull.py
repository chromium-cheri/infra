# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import subprocess
import sys


def main():
  parser = argparse.ArgumentParser()
  parser.add_argument('--image', required=True, help='Which image to pull.')
  parser.add_argument(
      '--config-file',
      required=True,
      help='Location of the Docker config file.')

  args, command = parser.parse_known_args()
  if command and command[0] == '--':
    command = command[1:]

  cmd = [
      'docker',
      '--config',
      args.config_file,
      'pull',
  ]

  cmd.append(args.image)
  try:
    subprocess.check_call(cmd)
  except subprocess.CalledProcessError as e:
    return e.returncode


if __name__ == '__main__':
  sys.exit(main())
