#!/usr/bin/env python
import datetime
import json
import logging
import math
import optparse
import sys

logging.basicConfig(level=logging.WARNING)


def load_stdin():
  try:
    return json.load(sys.stdin)
  except ValueError:
    return None


def load_file(file):
  return json.load(open(file))


def get_args():
  parser = optparse.OptionParser()
  parser.add_option(
      '-p',
      '--period',
      type='int',
      default=30,
      help='How many days in the past to consider *recent*')
  return parser.parse_args()


def average(x):
  if x:
    return sum(x) / len(x)
  return 0


def display_date(unix_time):
  return datetime.datetime.fromtimestamp(unix_time).strftime('%Y-%m-%d')


def compute_stats(builder, builder_data, period, threshold):
  """Compute the stats for a single builder."""
  results = {
      'TP': 0.0,
      'TN': 0.0,
      'FP': 0.0,
      'FN': 0.0,
  }
  logging.info('computing stats for %s', builder)
  days = {}
  for item in builder_data:
    status_code, _reason, build_data = item
    if status_code != 200:
      logging.info('skipping invalid result, %s', repr(item))
      continue
    times, build_number, result_code = build_data
    start, _end = times
    # Distinguish only pass and non-pass:
    if result_code == 2:
      result_code = 'FAIL'
    else:
      result_code = 'PASS'

    day = int(start / 86400)  # Whole days since unix epoch.
    days.setdefault(day, {'FAIL': 0, 'PASS': 0})
    days[day][result_code] += 1

  recent_totals = {}
  for day, day_data in days.iteritems():
    recent_totals.setdefault(day, {'FAILURES': 0, 'RECENT_FAILURES': 0})
    if 'FAIL' in day_data:
      recent_totals[day]['FAILURES'] = day_data['FAIL']
      for i in range(1, period + 1):
        recent_totals.setdefault(day + i, {'FAILURES': 0, 'RECENT_FAILURES': 0})
        future_day_data = recent_totals[day + i]
        future_day_data['RECENT_FAILURES'] += day_data['FAIL']

  for day in sorted(recent_totals.keys()):
    day_data = recent_totals[day]
    day_result = 'TN'
    if day_data.get('FAILURES') and day_data.get('RECENT_FAILURES', 0
                                                 ) >= threshold:
      day_result = 'TP'
    elif day_data.get('FAILURES'):
      day_result = 'FN'
    elif day_data.get('RECENT_FAILURES', 0) >= threshold:
      day_result = 'FP'
    results[day_result] += 1.0

  tp = results['TP']
  fp = results['FP']
  tn = results['TN']
  fn = results['FN']

  try:
    total = tp + fp + tn + fn
    negative = tn + fn
    efficiency = negative/total
    sensitivity = tp / (tp + fn)
    r = efficiency * sensitivity * sensitivity
    print ','.join(map(str,[
                period,
                sensitivity,
                efficiency,
                r,
    ]))
  except ZeroDivisionError:
    pass


def main():
  options, args = get_args()
  data = {}
  if args:
    logging.info('loading files named in command line')
    for filename in args:
      logging.debug('loading %s', filename)
      data.update(load_file(filename))
  else:
    logging.info('loading content from standard input')
    stdin_data = load_stdin()
    if not stdin_data:
      raise RuntimeError(
          'No json filenames specified, nor json content in standard input')
    data.update(load_stdin)

  for builder in data:
    print 'data for ' + builder
    for i in range(1, 30):
      for j in range(1, 2):
        compute_stats(builder, data[builder], i, j)

  return 0


if __name__ == '__main__':
  sys.exit(main())
