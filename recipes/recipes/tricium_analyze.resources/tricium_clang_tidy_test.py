#!/usr/bin/env python2

import io
import json
import logging
import unittest

import tricium_clang_tidy as tidy


class _SilencingFilter:

  def filter(self, _record):
    return 0


class Tests(unittest.TestCase):

  def _silence_logs(self):
    root = logging.getLogger()
    filt = _SilencingFilter()
    root.addFilter(filt)
    self.addCleanup(root.removeFilter, filt)

  def test_broken_yaml_is_parse_error(self):
    with self.assertRaises(tidy._ParseError) as err:
      list(tidy._parse_tidy_fixes_file(io.StringIO(u'{')))
    self.assertIn('Broken yaml', str(err.exception))

    with self.assertRaises(tidy._ParseError) as err:
      # Missing keys
      list(tidy._parse_tidy_fixes_file(io.StringIO(u'{"Diagnostics": [{}]}')))
    self.assertIn('missing key', str(err.exception))

  def test_successful_tidy_file_parses(self):
    self.assertEqual([], list(tidy._parse_tidy_fixes_file(io.StringIO(u''))))

    tidy_diags = [
        tidy._TidyDiagnostic(
            file_path='foo', file_offset=1, diag_name='-Wfoo', message='bar')
    ]

    # YAML doesn't have a dumps() on my local machine, and io.StringIO, which
    # is the py3-compatible way, only accepts unicode. So use JSON.
    yaml_file = io.StringIO(
        json.dumps({
            'Diagnostics': [{
                'DiagnosticName': tidy_diags[0].diag_name,
                'DiagnosticMessage': {
                    'Message': tidy_diags[0].message,
                    'FilePath': tidy_diags[0].file_path,
                    'FileOffset': tidy_diags[0].file_offset,
                },
            }],
        }).decode('utf-8'))
    self.assertEqual(list(tidy._parse_tidy_fixes_file(yaml_file)), tidy_diags)

  def test_generate_tidy_actions_actually_builds_everything(self):
    chunk_size = 2
    has_built = set()

    def builder(what_to_build):
      what_to_build = set(what_to_build)
      self.assertLessEqual(len(what_to_build), chunk_size)
      self.assertEqual(what_to_build & has_built, set())
      has_built.update(what_to_build)
      return []

    what_to_build = ['foo.cc', 'bar.cc', 'baz.cc']
    objects_to_build = [name + '.o' for name in what_to_build]
    compile_commands = [
        tidy._CompileCommand(
            target_name=obj,
            file_abspath='/%s' % name,
            file=name,
            directory='/in',
            command=['whee'],
        ) for name, obj in zip(what_to_build, objects_to_build)
    ]

    actions, failed = tidy._generate_tidy_actions(
        '/out', ['/%s' % x for x in what_to_build], builder, compile_commands,
        chunk_size)
    self.assertEqual(failed, [])
    self.assertEqual(set(objects_to_build), has_built)
    self.assertEqual(actions, [
        tidy._TidyAction(
            cc_file=cmd.file_abspath,
            target=cmd.target_name,
            in_dir=cmd.directory,
            flags=cmd.command) for cmd in compile_commands
    ])

  def test_generate_tidy_actions_doesnt_crash_on_nonexistent_files(self):
    self._silence_logs()

    builder_called_with = set()

    def builder(what_to_build):
      builder_called_with.update(set(what_to_build))
      return []

    compile_commands = [
        tidy._CompileCommand(
            target_name='foo.cc.o',
            file_abspath='/foo.cc',
            file='foo.cc',
            directory='/in',
            command=['whee'],
        )
    ]

    actions, failed = tidy._generate_tidy_actions('/out',
                                                  ['/foo.cc', '/bar.cc'],
                                                  builder, compile_commands)
    self.assertEqual(failed, [])
    self.assertEqual(actions, [
        tidy._TidyAction(
            cc_file='/foo.cc', target='foo.cc.o', in_dir='/in', flags=['whee'])
    ])
    self.assertEqual(builder_called_with, set(x.target for x in actions))

  def test_generate_tidy_actions_functions_with_no_filter(self):
    builder_called_with = set()

    def builder(what_to_build):
      builder_called_with.update(set(what_to_build))
      return []

    compile_commands = [
        tidy._CompileCommand(
            target_name='foo.cc.o',
            file_abspath='/foo.cc',
            file='foo.cc',
            directory='/in',
            command=['whee'],
        )
    ]

    actions, failed = tidy._generate_tidy_actions('/out', None, builder,
                                                  compile_commands)
    self.assertEqual(failed, [])
    self.assertEqual(actions, [
        tidy._TidyAction(
            cc_file='/foo.cc', target='foo.cc.o', in_dir='/in', flags=['whee'])
    ])
    self.assertEqual(builder_called_with, set(x.target for x in actions))

  def test_generate_tidy_actions_reports_failures(self):
    self._silence_logs()

    builder_called_with = set()

    def builder(what_to_build):
      builder_called_with.update(set(what_to_build))
      return list(what_to_build)

    compile_commands = [
        tidy._CompileCommand(
            target_name='foo.cc.o',
            file_abspath='/foo.cc',
            file='foo.cc',
            directory='/in',
            command=['whee'],
        )
    ]

    actions, failed = tidy._generate_tidy_actions('/out', None, builder,
                                                  compile_commands)
    self.assertEqual(failed, ['/foo.cc'])
    self.assertEqual(actions, [
        tidy._TidyAction(
            cc_file='/foo.cc', target='foo.cc.o', in_dir='/in', flags=['whee'])
    ])
    self.assertEqual(builder_called_with, set(x.target for x in actions))

  def test_run_all_tidy_actions_reports_everything(self):
    self._silence_logs()

    binary = object()
    actions = [
        tidy._TidyAction(
            cc_file='timeout', target='timeout.o', in_dir='in/', flags=[]),
        tidy._TidyAction(
            cc_file='fail', target='fail.o', in_dir='in/', flags=[]),
        tidy._TidyAction(
            cc_file='success', target='success.o', in_dir='in/', flags=[]),
    ]

    good_diag = tidy._TidyDiagnostic(
        file_path='whee', file_offset=1, diag_name='-Whee', message='whee')
    bad_diag = tidy._TidyDiagnostic(
        file_path='oh_no', file_offset=1, diag_name='-Whee', message='oh no')

    def runner(arg_binary, action):
      self.assertIs(arg_binary, binary)
      if action.cc_file == 'timeout':
        return None, '', []
      if action.cc_file == 'fail':
        return 1, '', [bad_diag]
      self.assertEqual(action.cc_file, 'success')
      return 0, '', [good_diag]

    failed_cc_files, timed_out_cc_files, findings = tidy._run_all_tidy_actions(
        actions,
        runner,
        tidy_jobs=len(actions),
        clang_tidy_binary=binary,
        use_threads=True)

    self.assertEqual(failed_cc_files, {'fail'})
    self.assertEqual(timed_out_cc_files, {'timeout'})
    self.assertEqual(findings, {good_diag, bad_diag})


if __name__ == '__main__':
  unittest.main()
