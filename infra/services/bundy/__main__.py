# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import logging
import os
import urlparse
import sys

LOGGER = logging.getLogger('main')

from infra.services.bundy.inner_loop import (
    inner_loop, DEFAULT_CONFIG_REF, DEFAULT_REPO_DIR)

from infra.services.bundy.support import git, config_ref


def parse_args(args):  # pragma: no cover
  def check_url(s):
    parsed = urlparse.urlparse(s)
    if parsed.scheme not in ('https', 'git', 'file'):
      raise argparse.ArgumentTypeError('Repo URL must be https, git or file.')
    if not parsed.path.strip('/'):
      raise argparse.ArgumentTypeError('URL is missing a path?')
    return git.Repo(s)

  parser = argparse.ArgumentParser('python -m %s' % __package__)
  g = parser.add_mutually_exclusive_group()
  g.set_defaults(log_level=logging.WARN)
  g.add_argument('--quiet', action='store_const', const=logging.ERROR,
                 dest='log_level', help="Make the output quieter.")
  g.add_argument('--verbose', action='store_const', const=logging.INFO,
                 dest='log_level', help="Make the output louder.")
  g.add_argument('--debug', action='store_const', const=logging.DEBUG,
                 dest='log_level', help="Make the output really loud.")
  parser.add_argument('--dry_run', action='store_true',
                      help='do not actually push anything.')
  parser.add_argument('--config_ref', metavar='REF', default=DEFAULT_CONFIG_REF,
                      help="The config ref to use (default: %(default)s)")
  parser.add_argument(
      '--repo_dir', metavar='DIR', default=DEFAULT_REPO_DIR,
      help="The directory to use for git clones (default: %(default)s)")

  parser.add_argument('repo', nargs=1, help="The url of the repo to act on.",
                      type=check_url)
  opts = parser.parse_args(args)

  logging.basicConfig(level=opts.log_level)

  repo = opts.repo[0]
  repo.dry_run = opts.dry_run
  repo.repos_dir = os.path.abspath(opts.repo_dir)
  try:
    LOGGER.info('making repo dir: %s', repo.repos_dir)
    os.makedirs(repo.repos_dir)
  except OSError as e:
    if e.errno != 17:  # EEXISTS
      raise

  return repo, config_ref.ConfigRef(git.Ref(repo, opts.config_ref))


def main(args):  # pragma: no cover
  repo, cref = parse_args(args)
  repo.reify()

  loop_count = 0
  try:
    while True:
      print
      try:
        inner_loop(loop_count, repo, cref)
      except KeyboardInterrupt:
        pass
      except Exception:
        LOGGER.exception('Uncaught exception in inner_loop')
      loop_count += 1
  except KeyboardInterrupt:
    LOGGER.warn('Stopping due to KeyboardInterrupt')

  return 0


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
