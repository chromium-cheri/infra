# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for cmdparser.py."""

import unittest

from infra_internal.services.cq import cmdparser


def make_options(work_dir='fake', cq_project='test_project'):
  parser = cmdparser.make()
  return cmdparser.process(parser, [
    '--project', cq_project,
    '--work-dir', work_dir,
    '--credential-file', 'fake_creds',
    '--buildbucket-hostname', 'fake_bucket',
    '--luci-config-hostname', 'fake-luci-config.appspot.com',
    '--cia-hostname', 'fake_cia',
    '--no-cached-config',
    '--ts-mon-config-file', 'do NOT use',
    '--ts-mon-credentials', '',
    # This is to prevert ts_mon flush thread to be created.
    '--ts-mon-flush', 'manual',
  ])


class CmdParserTest(unittest.TestCase):
  def test_for_coverage(self):
    opts = make_options('dir', 'proj')
    self.assertEqual(opts.work_dir, 'dir')
    self.assertEqual(opts.project, 'proj')
