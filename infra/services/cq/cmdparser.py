# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import argparse
import sys

from infra_libs import logs
from infra_libs import ts_mon


def make():
  """Returns ArgumentParser for CQ daemon."""
  parser = argparse.ArgumentParser(description=sys.modules['__main__'].__doc__)

  # TODO(tandrii): support 'cq version' to print version and exit.

  parser.add_argument(
      '--no-dry-run',
      action='store_false',
      dest='dry_run',
      default=True,
      help='Run for real instead of dry-run mode which is the default. '
           'In dry-run mode, CQ will not have any side effects on '
           'external systems such Gerrit')
  parser.add_argument(
      '--work-dir', dest='work_dir', required=True,
      help='Absolute path to the directory for CQ to store caches in.')
  parser.add_argument(
      '-p',
      '--poll-interval',
      type=int,
      default=10,
      help='Minimum delay between each polling loop, default: %(default)s')
  parser.add_argument(
      '--project',
      help='LUCI config project name to run the commit queue for.')
  parser.add_argument(
      '--no-cached-config', dest='use_cached_config', default=True,
      action='store_false',
      help='If provided, LUCI config will always be contacted directly, '
           'regardless of existence of on-disk cache.')
  parser.add_argument(
      '--suicide-on-config-change', dest='suicide_on_config_change',
      action='store_true', default=False,
      help='Instructs CQ to poll LUCI config regularly and self-terminate '
           'if config CQ is running is outdated.'
           'Intended use: in production CQ is deployed under service manager '
           'which has no idea about LUCI config changes, but will dutifully '
           'auto-restart CQ if CQ terminates.')
  parser.add_argument(
      '--credential-file', dest='credential_file', required=True,
      help='Path to json file containing service account credential. '
           'This account will be used for all external systems communication '
           'except Gerrit (uses ~/.netrc or ~/.gitcookies) '
           'and tsmon (uses default creds location on a machine).')

  buildbucket_group = parser.add_argument_group('Buildbucket options')
  buildbucket_group.add_argument(
      '--buildbucket-hostname',
      help='Buildbucket hostname',
      default='cr-buildbucket.appspot.com')

  luci_config_group = parser.add_argument_group('Luci-config options')
  luci_config_group.add_argument(
      '--luci-config-hostname',
      help='Hostname to access luci-config app',
      default='luci-config.appspot.com')

  luci_token_server_group = parser.add_argument_group(
      'Luci-token-server options')
  luci_token_server_group.add_argument(
      '--luci-token-server-hostname',
      help='Hostname to access luci-token-server app',
      default='luci-token-server.appspot.com')

  cia_group = parser.add_argument_group('Chrome-infra-auth options')
  cia_group.add_argument(
      '--cia-hostname', default='chrome-infra-auth.appspot.com',
      help='Hostname to access chrome-infra-auth app')

  logs.add_argparse_options(parser)
  ts_mon.add_argparse_options(parser)
  parser.set_defaults(
      logs_black_list=r'oauth2client\.crypt',
      logs_program_name='default',  # Overridden later if not changed.
      logs_debug_file=True,
      ts_mon_target_type='task',
      ts_mon_task_service_name='commit_queue',
  )
  return parser


def process(parser, args):
  """Parses and validates args, sets defaults, and returns options."""
  opts = parser.parse_args(args)

  # Set default argument values that depend on the project name.
  if not opts.ts_mon_task_job_name:
    opts.ts_mon_task_job_name = opts.project
  if opts.logs_program_name == 'default':
    opts.logs_program_name = 'cq-%s' % opts.project

  # Configure dry run mode.
  if opts.dry_run:
    # Set default buildbucket values.
    if not opts.buildbucket_hostname:
      opts.buildbucket_hostname = 'cr-buildbucket-test.appspot.com'

  logs.process_argparse_options(opts)
  ts_mon.process_argparse_options(opts)
  return opts
