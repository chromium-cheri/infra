# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


"""Analyze WfAnalysis entities and their pipelines/tryjobs/swarmjobs.

This works on locally available pickled objects pulled via bottleneck_query.py

The purpose of the analysis this script performs is to locate the parts of the
process that have the biggest impact in the total turnaround time for successful
analyses, so that the process can be streamlined.
"""

import datetime
import pickle
import os
import re
import sys
import time

from collections import defaultdict
import optparse
import numpy

_APPENGINE_SDK_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir,
                                  os.path.pardir, os.path.pardir,
                                  os.path.pardir, os.path.pardir,
                                  'google_appengine')
sys.path.insert(1, _APPENGINE_SDK_DIR)
from google.appengine.ext import ndb

_REMOTE_API_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)
import remote_api
from model.wf_analysis import WfAnalysis


# Global stats
all_labels = set()
by_status = defaultdict(int)


def coalesce(labels):
  """Replace variable elements in event labels.

  Replaces hashes with <hash>, test names with <test>, builder names with
  <builder>, etc. Also keeps track of all the labels produced via an external
  set().

  Args:
    labels: an iterable of strings
  Returns:
    a list of strings of the same size as the input with the appropriate
    replacements.
  """
  hash_re = '[a-fA-F0-9]{40}'
  results = []
  for label in labels:
    result = re.sub(hash_re, '<hash>', label)
    result = re.sub(r'\S*\.test <hash>',
                    '<test>.test <hash>',
                    result)
    result = re.sub(r'\S* on \S*\.test <hash>',
                    '<test> on <builder>.test <hash>',
                    result)
    result = re.sub(r'\(<hash>\) on \S*]',
                    '(<hash>) on <builder>]',
                    result)
    result = re.sub(r'\.\d+$]',
                    '',
                    result)
    all_labels.add(result)
    results.append(result)
  return tuple(results)


def LoadFilterAndSortRecords(options):
  loaded_records = pickle.load(open('records.pickle'))
  sorted_records = []
  # Filter by Status
  if options.status != 'all':
    allowed_statuses = map(int, options.status.split(','))
  # go over all records
  for k, v in loaded_records.iteritems():
    # Filter by Status
    if options.status != 'all' and v['result_status'] not in allowed_statuses:
      continue
    # Filter by date
    if options.before:
      cutoff = datetime.datetime(*time.strptime(options.before, '%Y-%m-%d')[:6])
      if v['request_time'] > cutoff:
        continue
    sorted_record = []
    # Go over each event
    for label, t in v.iteritems():
      if isinstance(t, datetime.datetime):
        sorted_record.append((t, label))
      else:
        by_status[t] += 1
    # Sort by ts
    sorted_record.sort()

    # Filter events that occur before a specific events
    if options.after:
      result = []
      copy_all = False
      for x in sorted_record:
        if copy_all or x[1] == options.after:
          copy_all = True
          result.append(x)
      sorted_record = result
    sorted_records.append((sorted_record, k))
  return sorted_records, loaded_records


def AggregateTransitions(sorted_records, loaded_records):
  transitions = defaultdict(list)
  adjacent = defaultdict(int)
  examples = {}
  totals = defaultdict(float)
  for record, k in sorted_records:
    for i in range(len(record) -1):
      label_pair = None
      if record[i][1].endswith('.start'):
        label_pair = record[i][1], record[i][1].replace('.start', '.end')
        if label_pair[1] in loaded_records[k].keys():
          start = loaded_records[k][label_pair[0]]
          end = loaded_records[k][label_pair[1]]
          interval = (end - start).total_seconds()
          if interval > 0:
            transitions[coalesce(label_pair)].append(interval)
            totals[coalesce(label_pair)] += interval
            examples[coalesce(label_pair)] = k, record
          else:
            print label_pair, 'weird'
      transition = (record[i][1], record[i + 1][1])
      if label_pair == transition:
        adjacent[coalesce(label_pair)] += 1
        continue
      start = record[i][0]
      end = record[i + 1][0]
      if (isinstance(start, datetime.datetime) and
          isinstance(end, datetime.datetime)):
        interval = (end - start).total_seconds()
        adjacent[coalesce(transition)] += 1
        transitions[coalesce(transition)].append(interval)
        examples[coalesce(transition)] = k, record
        totals[coalesce(transition)] += interval

  result = [{
      'median': numpy.percentile(t, 50),
      '90p': numpy.percentile(t, 90),
      'max': max(t),
      'count': len(t),
      'transition': transition,
      'total_time': totals[transition],
      'adjacent_count': adjacent[transition],
      'example': examples[transition]
  } for transition, t in transitions.iteritems()]

  print 'Processed %d analyses' % len(sorted_records)

  return result


def main():
  # TODO: add help texts for all these options.
  parser = optparse.OptionParser()
  parser.add_option('-s', '--status', default='30')
  parser.add_option('--status_counts', action='store_true')
  parser.add_option('-m', '--min_transition_count', type='int', default=10)
  parser.add_option('-t', '--top', type='int', default=100)
  parser.add_option('-o', '--sort', type='str', default='median')
  parser.add_option('-x', '--example', action='store_true')
  parser.add_option('-l', '--label_count', action='store_true')
  parser.add_option('-a', '--after')
  parser.add_option('-b', '--before')
  parser.add_option('-f', '--label_filter')
  parser.add_option('-n', '--no_composites', action='store_true')
  # TODO: selective coalesce
  # TODO: only label pairs
  options, _ = parser.parse_args()

  # Results
  aggregated_transitions = AggregateTransitions(
      *LoadFilterAndSortRecords(options))

  # Filter out short transitions (< 0.1 seconds) and uncommon transitions.
  aggregated_transitions = [
      x for x in aggregated_transitions
      if x['count'] >= options.min_transition_count and x['median'] > 0.1]

  # Sort transition aggregates
  key = options.sort
  reverse = False
  if key.startswith('-'):
    key = key[1:]
    reverse = True
  aggregated_transitions.sort(key=lambda x: x[key], reverse=reverse)

  # assemble <options.top> rows of results
  result_count = options.top
  for r in aggregated_transitions:
    if display(r, options):
      result_count -= 1
    if not result_count:
      break

  # Show global stats
  if options.status_counts:
    print by_status
  if options.label_count:
    print len(all_labels), 'different labels found'


def display(r, options):
  if options.no_composites and not r['adjacent_count']:
    return False
  if options.label_filter and options.label_filter not in ''.join(
      r['transition']):
    return False
  _from, _to = r['transition']
  if _from.replace('.start', '.end') == _to:
    r['transition_text'] = _from.replace('.start', '')
  else:
    r['transition_text'] = '%s -> %s' % (_from, _to)
  r['adjacent_percentage'] = r['adjacent_count'] * 100 / r['count']
  print ('%(transition_text)s:\n'
         '\tn: %(count)d, median: %(median)0.2fs, 90p: %(90p)0.2fs, Max: '
         '%(max)0.2fs, Total: %(total_time)02fs, '
         'Adj.: %(adjacent_percentage)d%%' % r)

  # Show example analysis time series.
  if options.example:
    print r['example'][0]
    for ts, event in r['example'][1]:
      print '\t', str(ts), event
  return True


if __name__ == '__main__':
  main()
