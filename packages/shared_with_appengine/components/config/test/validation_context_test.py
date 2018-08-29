#!/usr/bin/env python
# Copyright 2015 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

import logging
import sys
import unittest

import mock

from components.config import validation_context


class ValidationContextTestCase(unittest.TestCase):
  def test_logs_and_prefix(self):
    ctx = validation_context.Context()
    self.assertFalse(ctx.result().has_errors)

    ctx.error('hello %s', 'world')
    self.assertTrue(ctx.result().has_errors)

    with ctx.prefix('prefix %d ', 3):
      ctx.warning('warning %s', 2)

    with ctx.prefix('non-ascii %s', u'\xf0\x9f\x90\xb1'):
      ctx.error('no cat')

    self.assertEqual(
      ctx.result(),
      validation_context.Result(
        messages=[
          validation_context.Message(
              severity=logging.ERROR, text='hello world'),
          validation_context.Message(
              severity=logging.WARNING, text='prefix 3 warning 2'),
          validation_context.Message(
              severity=logging.ERROR, text='non-ascii no cat'),
        ],
      ),
    )

  def test_raise_on_error(self):
    class Error(Exception):
      pass
    ctx = validation_context.Context.raise_on_error(
      prefix='prefix', exc_type=Error)
    ctx.info('this should not raise')
    with self.assertRaisesRegexp(Error, '^prefix.*'):
      ctx.error(1)
    ctx_no_prefix = validation_context.Context.raise_on_error(exc_type=Error)
    with self.assertRaises(Error):
      ctx_no_prefix.error(1)

  def test_logging(self):
    logger = mock.Mock()
    ctx = validation_context.Context.logging(logger=logger)

    for severity in ('debug', 'info', 'warning', 'error', 'critical'):
      logger.log.reset_mock()
      getattr(ctx, severity)(severity)
      logger.log.assert_called_once_with(getattr(logging, severity.upper()),
                                         severity)


if __name__ == '__main__':
  if '-v' in sys.argv:
    unittest.TestCase.maxDiff = None
  unittest.main()
