# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""List and cat logs in the infra cloud.

Commands:
  list                  Lists all log types
  list <log>            Lists all machines that write this log
  cat <log>             Prints a log from all machines
  cat <log> <machine>   Prints a log from one machine
"""
import argparse
import dateutil.parser
import datetime
import logging
import sys

from infra.tools.log import log
import infra_libs


# https://chromium.googlesource.com/infra/infra/+/master/infra_libs/logs/README.md
LOGGER = logging.getLogger(__name__)


def parse_days_ago_or_timestamp(value):
  """Parses value either as int number of days into timedelta or absolute UTC
  datetime.datetime."""
  try:
    return datetime.timedelta(days=-int(value))
  except ValueError:
    try:
      return dateutil.parser.parse(value.strip().rstrip('UTC') + ' UTC')
    except ValueError as e:
      raise argparse.ArgumentTypeError(e.message)


class Log(infra_libs.BaseApplication):
  DESCRIPTION = sys.modules['__main__'].__doc__
  PROG_NAME = 'log'
  USES_STANDARD_LOGGING = False
  USES_TS_MON = False

  def add_argparse_options(self, parser):
    super(Log, self).add_argparse_options(parser)

    parser.add_argument('--project', '-p', default=log.PROJECT_ID)
    parser.add_argument('--service', '-s', default=log.SERVICE_NAME)
    parser.add_argument('--limit', '-l', type=int, default=20000)

    parser.add_argument(
        '--from', dest='from_', default=datetime.timedelta(days=-2),
        type=parse_days_ago_or_timestamp,
        help='Get logs from this many days ago '
             'OR from this UTC timestamp YYYY-DD-MM HH:MM:SS')
    parser.add_argument(
        '--until', default=datetime.timedelta(),
        type=parse_days_ago_or_timestamp,
        help='Number of days to look until OR '
             'until this UTC timestamp YYYY-DD-MM HH:MM:SS')

    parser.add_argument('command', help='')
    parser.add_argument('target', nargs='*', help='', default=None)

    def error_handler(message):  # pragma: no cover
      parser.print_help()
      sys.stderr.write('\nerror: %s\n' % message)
      sys.exit(2)
    parser.error = error_handler

  def main(self, args):
    if args.command == 'auth':  # pragma: no cover
      log.LogQuery._auth()
      return

    # --from and --until could be relative timedeltas to now, so use the same
    # *now* for both.
    now = datetime.datetime.utcnow()

    time_filter_from = True
    if isinstance(args.from_, datetime.timedelta):
      args.from_ = now + args.from_
      time_filter_from = False

    time_filter_until = True
    if isinstance(args.until, datetime.timedelta):
      args.until = now + args.until
      time_filter_until = False

    cl = log.LogQuery(args.project, args.service)
    cl._actually_init()

    if args.command == 'list':  # pragma: no branch
      if len(args.target) == 1:  # pragma: no cover
        return cl.list_logs(args.target[0], args.from_, args.until)
      elif len(args.target) == 0:
        return cl.list_logs(None, args.from_, args.until)
      else:  # pragma: no cover
        self.parser.error(
            'Invalid number of targets for list (expected 0 or 1)')
    elif args.command == 'cat':  # pragma: no cover
      assert(len(args.target) in (1, 2))
      log_name = args.target[0]
      resource = args.target[1] if args.target[1:] else None
      return cl.cat(log_name, resource, args.from_, args.until, args.limit,
                    time_filter_from, time_filter_until)
    elif args.command == 'help':  # pragma: no cover
      self.parser.print_help()
    else:  # pragma: no cover
      self.parser.error('Unkown command: %s' % args.command)


if __name__ == '__main__':
  Log().run()
