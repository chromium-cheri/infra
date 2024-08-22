# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import os
import sys


def main():
  parser = argparse.ArgumentParser()
  parser.add_argument("input", type=argparse.FileType())
  options = parser.parse_args()

  with open("gen/foo_pb.py", "w") as f:
    f.write("")
  return 0


if __name__ == "__main__":
  sys.exit(main())
