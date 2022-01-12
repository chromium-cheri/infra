# Copyright 2021 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

#py3Only

# [VPYTHON:BEGIN]
# python_version: "3.8"
# wheel: <
#   name: "infra/python/wheels/zstandard/${vpython_platform}"
#   version: "version:0.16.0"
# >
# [VPYTHON:END]

import os
import sys

import zstandard


def main(argv):
  print("hello")
  print(argv)
  print(os.listdir(argv[1]))
  print("hello")
  print(os.getcwd())
  print("hello")
  print(os.listdir(getcwd()))


if __name__ == '__main__':
  sys.exit(main(sys.argv))
