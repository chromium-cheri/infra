#!/usr/bin/env python
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import glob
import os
import shutil
import sys
import tempfile

import infra
from infra.services import bundy

BUNDY_PATH = os.path.abspath(os.path.dirname(bundy.__file__))

ROOT_PATH = os.path.abspath(os.path.dirname(os.path.dirname(infra.__file__)))
EXPECT_PATH = os.path.join(
    ROOT_PATH, '..', 'build', 'scripts', 'slave', 'unittests')
DEPOT_TOOLS_PATH = os.path.join(ROOT_PATH, '..', 'depot_tools')
sys.path.insert(0, EXPECT_PATH)
sys.path.insert(0, DEPOT_TOOLS_PATH)

import expect_tests  # pylint: disable=F0401

def GenTests(tmpdir):
  from .test import bundy_smoketests_main

  for test in bundy_smoketests_main.GenTests(tmpdir):
    yield test

  from .test import ALL_TESTS
  for test_mod in ALL_TESTS:
    for test in expect_tests.UnitTestModule(test_mod):
      yield test


#### Actual tests
def wrap_main():  # pragma: no cover
  suffix = '.bundy_smoketests'
  tmpdir = tempfile.mkdtemp(suffix)
  for p in glob.glob(os.path.join(os.path.dirname(tmpdir), '*'+suffix)):
    if p != tmpdir:
      shutil.rmtree(p)

  try:
    expect_tests.main(
        'bundy_tests',
        lambda: GenTests(tmpdir),
        [
            os.path.join(BUNDY_PATH, '*.py'),
            os.path.join(BUNDY_PATH, 'test', '*_test.py'),
        ], [
            os.path.join(BUNDY_PATH, os.path.basename(__file__)),
        ],
        cover_branches=True,
    )
  finally:
    try:
      shutil.rmtree(tmpdir)
    except Exception:
      pass

if __name__ == '__main__':
  wrap_main()
