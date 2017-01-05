# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import re
import unittest

from libs import config_schema


class ConfigSchemaTest(unittest.TestCase):

  def testConfigPathInBadConfig(self):
    e = config_schema.BadConfig('error', 'a')
    e.AddParentConfigName('parent')
    self.assertEqual('parent->a', e.GetConfigPath())
    e.AddParentConfigName('root')
    self.assertEqual('root->parent->a', e.GetConfigPath())
    self.assertEqual('error (root->parent->a)', repr(e))

  def testNotRequireAndDefaultIsNotSet(self):
    self.assertRaises(config_schema.BadConfig, config_schema.ConfigBase,
                      required=False)

  def testValidationFunctionIsNotAFunction(self):
    self.assertRaises(config_schema.BadConfig, config_schema.ConfigBase,
                      validation_function=123)

  def testGroup(self):
    config = config_schema.Group(
        a=config_schema.String(str),
        b=config_schema.Number(int))
    data = {'a': 'hello', 'b': 123}
    config.Bind(data)
    self.assertEqual('hello', config.a)
    self.assertEqual(123, config.b)
    for k in config:
      self.assertEqual(data[k], config[k])
    self.assertEqual(2, len(config))
    self.assertEqual(config, data)
    self.assertEqual(data, config.ToJsonish())

  def testGroupNullable(self):
    config = config_schema.Group(a=config_schema.String(), nullable=True)
    config.Bind(None)
    self.assertEqual(0, len(config))
    self.assertEqual(config, None)
    self.assertIsNone(config.ToJsonish())
    self.assertRaises(KeyError, lambda i: config[i], 'a')

  def testGroupEmpty(self):
    config = config_schema.Group(a=config_schema.String())
    self.assertRaises(config_schema.BadConfig, config.Bind, {})

    config = config_schema.Group(a=config_schema.String(), empty_ok=True)
    config.Bind({})
    self.assertEqual(config, {})

  def testDict(self):
    config = config_schema.Dict(lambda: config_schema.String(str))
    config.Bind({'a': 'a', 'b': 'b'})
    for k in config:
      self.assertTrue(isinstance(config[k], str))
      self.assertEqual(k, config[k])
    self.assertEqual(2, len(config))
    self.assertEqual(config, {'a': 'a', 'b': 'b'})
    self.assertNotEqual(config, 123)  # Not a mapping.
    self.assertNotEqual(config, {'a': 'a'})  # Not the same length.
    self.assertEqual({'a': 'a', 'b': 'b'}, config.ToJsonish())

  def testDictNullable(self):
    config = config_schema.Dict(lambda: config_schema.String(), nullable=True)
    config.Bind(None)
    self.assertEqual(0, len(config))
    self.assertEqual(config, None)
    self.assertIsNone(config.ToJsonish())
    self.assertRaises(KeyError, lambda i: config[i], 'a')

  def testDictEmpty(self):
    config = config_schema.Dict(lambda: config_schema.String())
    self.assertRaises(config_schema.BadConfig, config.Bind, {})

    config = config_schema.Dict(lambda: config_schema.String(), empty_ok=True)
    config.Bind({})
    self.assertEqual(config, {})

  def testList(self):
    config = config_schema.List(lambda: config_schema.String(str))
    config.Bind(['0', '1'])
    self.assertEqual(2, len(config))
    self.assertEqual('0', config[0])
    self.assertEqual(config, ['0', '1'])
    self.assertNotEqual(config, 123)  # Not a sequence.
    self.assertNotEqual(config, ['0'])  # Not the same length.
    self.assertEqual(['0', '1'], config.ToJsonish())
    for i, value in enumerate(config):
      self.assertTrue(isinstance(value, str))
      self.assertEqual(str(i), value)

  def testListNullable(self):
    config = config_schema.List(lambda: config_schema.String(), nullable=True)
    config.Bind(None)
    self.assertEqual(0, len(config))
    self.assertEqual(config, None)
    self.assertIsNone(config.ToJsonish())
    self.assertRaises(IndexError, lambda i: config[i], 1)

  def testListEmpty(self):
    config = config_schema.List(lambda: config_schema.String())
    self.assertRaises(config_schema.BadConfig, config.Bind, [])

    config = config_schema.List(lambda: config_schema.String(), empty_ok=True)
    config.Bind([])
    self.assertEqual([], config)

  def testListBindWithWrongTypedData(self):
    config = config_schema.List(lambda: config_schema.String())
    self.assertRaises(config_schema.BadConfig, config.Bind, ['1', 2])

  def testScalar(self):
    config = config_schema.Scalar(str, nullable=True)
    config.Bind(None)
    self.assertIsNone(config.value)
    self.assertIsNone(config.ToJsonish())

  def testScalarInvalidInnerType(self):
    self.assertRaises(config_schema.BadConfig, config_schema.Scalar, dict)

  def testNumberPassAllChecking(self):
    config = config_schema.Number(int, min_value=1, max_value=5)
    config.Bind(3)
    self.assertEqual(3, config.value)

  def testNumberFailChecking(self):
    config = config_schema.Number(int, min_value=1, max_value=5)
    self.assertRaises(config_schema.BadConfig, config.Bind, 0)
    self.assertRaises(config_schema.BadConfig, config.Bind, 6)

  def testStringWithoutRegex(self):
    config = config_schema.String(str)
    config.Bind('a')
    self.assertEqual('a', config.value)

  def testStringWithRegexAndMatch(self):
    config = config_schema.String(str, regex_pattern='^\d+$')
    config.Bind('123')
    self.assertEqual('123', config.value)

  def testStringWithRegexButNotMatch(self):
    config = config_schema.String(str, regex_pattern='1+')
    self.assertRaises(config_schema.BadConfig, config.Bind, 'a')

  def testCombination(self):
    string_list_schema = lambda: config_schema.List(
        lambda: config_schema.String(),
        empty_ok=True,
        required=False,
        default=[],
    )
    config = config_schema.Group(
        steps_for_masters_rules=config_schema.Group(
            global_config=config_schema.Group(
                unsupported_steps=string_list_schema(),
                empty_ok=True,
                required=True,
            ),
            supported_masters=config_schema.Dict(
                lambda: config_schema.Group(
                    supported_steps=string_list_schema(),
                    unsupported_steps=string_list_schema(),
                    check_global=config_schema.Scalar(
                        bool,
                        required=False,
                        default=True,
                    ),
                    empty_ok=True,
                    required=True,
                ),
                empty_ok=True,
                required=False,
                default={},
            ),
        ),
        builders_to_trybots=config_schema.Dict(
            lambda: config_schema.Dict(
                lambda: config_schema.Group(
                    mastername=config_schema.String(
                        inner_type=str,
                    ),
                    buildername=config_schema.String(
                        inner_type=str,
                    ),
                    strict_regex=config_schema.Scalar(
                        bool,
                        required=False,
                        default=False,
                    ),
                ),
                empty_ok=True,
                required=False,
                default={},
            ),
            empty_ok=True,
            required=False,
            default={},
        ),
        try_job_settings=config_schema.Group(
            allowed_response_error_times=config_schema.Number(
                int, min_value=0, max_value=20),
            empty_ok=False,
        ),
    )

    data = {
        'steps_for_masters_rules': {
            'global_config': {},
            'supported_masters': {
                'chromium': {},
                'chromium.gpu': {
                    'check_global': False,
                    'supported_steps': ['compile'],
                },
                'chromium.webkit': {
                    'unsupported_steps': ['webkit_tests'],
                },
            }
        },
        'builders_to_trybots': {
            'chromium': {
                'Android': {
                    'mastername': 'm1',
                    'buildername': 'b1',
                    'strict_regex': True,
                },
            },
            'chromium.win': {
                'Win Builder': {
                    'mastername': 'm2',
                    'buildername': 'b2',
                }
            },
        },
        'try_job_settings': {
            'allowed_response_error_times': 5,
        }
    }

    config.Bind(data)
    self.assertEqual(data, config.ToJsonish())
