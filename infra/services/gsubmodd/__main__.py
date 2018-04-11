# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import collections
import os
import sys
import urlparse

from google import protobuf

from infra.libs import git2
from infra.libs.service_utils import outer_loop
from infra.services.gsubmodd import gsubmodd
from infra.services.gsubmodd.proto import gsubmodd_config_pb2
from infra_libs import logs

# TODO: quit loading up this poor tuple with every new config option
# that comes along.
Options = collections.namedtuple('Options',
                                 'repo,config,loop_opts,dry_run,limit,extras')

def parse_args(args):           # pragma: no cover
  def check_url(s):
    parsed = urlparse.urlparse(s)
    if parsed.scheme not in ('https', 'git', 'file'):
      raise argparse.ArgumentTypeError(
          'Repo URL must use https, git, or file protocol.')
    if not parsed.path.strip('/'):
      raise argparse.ArgumentTypeError('URL is missing a path?');
    return git2.Repo(s)

  parser = argparse.ArgumentParser('./run.py %s ' % __package__)
  parser.add_argument('-c', '--config_file',
                      help='Name of a text-format protobuf file '
                      'containing configuration.')
  parser.add_argument('--dry_run', action='store_true',
                      help='Do not actually push anything.')
  parser.add_argument('repo', nargs=1, help='The URL of the repo to act on.',
                      type=check_url)
  parser.add_argument('--extra_submodule', action='append', default=[],
                      help='path=URL for supplemental submodule definitions.')
  parser.add_argument('--limit', type=int,
                      help='Maximum number of commits to process per interval')
  parser.add_argument('--repo_dir', metavar='DIR', default='local_clones',
                      help=('The directory to use for git clones '
                            '(default: %(default)s)'))
  logs.add_argparse_options(parser)
  outer_loop.add_argparse_options(parser)

  opts = parser.parse_args(args)
  repo = opts.repo[0]
  repo.repos_dir = os.path.abspath(opts.repo_dir)

  logs.process_argparse_options(opts)
  loop_opts = outer_loop.process_argparse_options(opts)

  return Options(repo, opts.config_file,
                 loop_opts, opts.dry_run, opts.limit, opts.extra_submodule)

def main(args):                 # pragma: no cover
  opts = parse_args(args)
  opts.repo.reify()

  config = gsubmodd_config_pb2.GsubmoddConfig()
  if opts.config:
    with open(opts.config, 'r') as fh:
      protobuf.text_format.Parse(fh.read(), config)
    # TODO: get config from some standard place TBD if not overridden
    # on command line

  loop_results = outer_loop.loop(
      task=lambda: gsubmodd.reify_submodules(opts.repo, config, opts.dry_run,
                                             opts.limit, opts.extras),
      sleep_timeout=lambda: config.interval,
      **opts.loop_opts)

  return 0 if loop_results.success else 1

if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
