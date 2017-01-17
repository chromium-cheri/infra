# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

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

all_labels = set()

def dehash(label_pair, one_label=None):
  global all_labels
  if label_pair:
    return dehash(None, label_pair[0]), dehash(None, label_pair[1])
  hash_re = '[a-fA-F0-9]{40}'
  result = re.sub(hash_re, '<hash>', one_label)
  result = re.sub(r'\S* on \S*\.test <hash>',
                  '<test> on <builder>.test <hash>',
                  result)
  result = re.sub(r'\S*\.test <hash>',
                  '<test>.test <hash>',
                  result)
  result = re.sub(r'\(<hash>\) on \S*]',
                  '(<hash>) on <builder>]',
                  result)
  result = re.sub(r'\.\d+$]',
                  '',
                  result)
  all_labels.add(result)
  return result

def isUTCLabel(l):
  parts = l.split('.')
  return len(parts) == 1 or l.startswith('waterfall.') or (
      len(parts) == 2 and l.endswith('_ts'))

def main():
  parser = optparse.OptionParser()
  parser.add_option('-s', '--status', default='30')
  parser.add_option('--status_counts', action='store_true')
  parser.add_option('-m', '--min_transition_count', type='int', default=10)
  parser.add_option('-t', '--top', type='int', default=100)
  parser.add_option('-x', '--example', action='store_true')
  parser.add_option('-l', '--label_count', action='store_true')
  parser.add_option('-a', '--after')
  parser.add_option('-b', '--before')
  parser.add_option('-f', '--label_filter')
  # TODO: selective dehash
  # TODO: only label pairs
  # TODO: exclude composite steps (label pairs with adj 0%)
  options, args = parser.parse_args()

  # Results
  by_status = defaultdict(int)
  records = pickle.load(open('records.pickle'))
  sorted_records = []
  normalized_records = {}

  # Filter by Status
  if options.status != 'all':
    allowed_statuses = map(int, options.status.split(','))
  # go over all records
  for k, v in records.iteritems():
    # Filter by Status
    if options.status != 'all' and v['result_status'] not in allowed_statuses:
      continue
    # Filter by date
    if options.before:
      cutoff = datetime.datetime(*time.strptime(options.before, '%Y-%m-%d')[:6])
      if v['request_time'] > cutoff:
        continue
    sorted_record = []
    normalized_record = {}
    # Go over each event
    for label, t in v.iteritems():
      # TODO: remove isUTCLabel after fixing data, and bottleneck query
      if isinstance(t, datetime.datetime):
        if isUTCLabel(label):
          t = t - datetime.timedelta(hours=8)
        sorted_record.append((t, label))
        normalized_record[label] = t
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
    normalized_records[k] = normalized_record

  # Aggregate transitions
  transitions = defaultdict(list)
  adjacent = defaultdict(int)
  examples = {}
  totals = defaultdict(float)
  for record, k in sorted_records:
    for i in range(len(record) -1):
      label_pair = None
      if record[i][1].endswith('.start'):
        label_pair = record[i][1], record[i][1].replace('.start', '.end')
        if label_pair[1] in normalized_records[k].keys():
          start = normalized_records[k][label_pair[0]]
          end = normalized_records[k][label_pair[1]]
          interval = (end - start).total_seconds()
          if interval > 0:
            transitions[dehash(label_pair)].append(interval)
            totals[dehash(label_pair)] += interval
            examples[dehash(label_pair)] = k, record
          else:
            assert False, 'Weird!'
      transition = (record[i][1], record[i + 1][1])
      if label_pair == transition:
        adjacent[dehash(label_pair)] += 1
        continue
      start = record[i][0]
      end = record[i + 1][0]
      if isinstance(start, datetime.datetime) and isinstance(end, datetime.datetime):
        interval = (end - start).total_seconds()
        adjacent[dehash(transition)] += 1
        transitions[dehash(transition)].append(interval)
        examples[dehash(transition)] = k, record
        totals[dehash(transition)] += interval

  # Sort transition aggregates
  sortable = [
      (numpy.percentile(t, 50),
       numpy.percentile(t, 90),
       max(t),
       len(t),
       transition,
       totals[transition],
       adjacent[transition],
       examples[transition])
      for transition, t in transitions.iteritems()]

  # Filter out short transitions (< 0.1 seconds) and uncommon transitions.
  sortable = [
      x for x in sortable if x[3] >= options.min_transition_count and x[0] > 0.1]
  sortable.sort(key=lambda x: x[5], reverse=True)

  # Truncate display list
  result_count = options.top
  result_count = result_count or len(sortable)
  for r in sortable[:result_count]:
    display(r, len(normalized_records), options)

    # Show example analysis time series.
    if options.example:
      print r[-1][0]
      for ts, event in r[-1][1]:
        print '\t', str(ts), event

  # Show counts by status.
  if options.status_counts:
    print by_status

  if options.label_count:
    print len(all_labels), 'different de-hashed labels found'


def display(r, total_records, options):
  (percentile_50, percentile_90, maximum, n, transition, total, adjacent_count,
   example) = r
  # Exclude records where median is close to max.
  # if 2 * percentile_50 >= maximum:
  #  return
  if options.label_filter and options.label_filter not in ''.join(transition):
    return
  _from, _to = transition
  if _from.replace('.start', '.end') == _to:
    transition_text = _from.replace('.start', '')
  else:
    transition_text = '%s -> %s' % (_from, _to)
  adjacent_percentage = adjacent_count * 100 / n
  print ('%s (%d occurreces in %d analyses):\n'
         '\tMedian: %0.2fs, 90p: %0.2f, Max: %0.2f, Total: %02f, '\
         'Adj. percentage: %d' % (
             transition_text, n, total_records, percentile_50, percentile_90,
             maximum, total, adjacent_percentage))



if __name__ == '__main__':
  main()
