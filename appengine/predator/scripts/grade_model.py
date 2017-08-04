# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
from datetime import date
from datetime import timedelta
import os
import sys

_ROOT_DIR = os.path.realpath(os.path.join(os.path.dirname(__file__),
                                          os.path.pardir))
_FIRST_PARTY_DIR = os.path.join(_ROOT_DIR, 'first_party')
sys.path.insert(1, _FIRST_PARTY_DIR)

from local_libs import script_util

script_util.SetUpSystemPaths(_ROOT_DIR)

_TODAY = date.today().strftime('%Y-%m-%d')
_A_YEAR_AGO = (date.today() - timedelta(days=365)).strftime('%Y-%m-%d')

from analysis.type_enums import CrashClient
from app.common.model import triage_status
from scripts import crash_iterator
from scripts import run_predator


def RunModelOnTestSet(client_id, app_id, start_date,
    end_date):  # pragma: no cover
  """Get pairs of (CrashAnalysis, Culprit) for a set of test cases.
  
  Args:
    client_id (CrashClient enum value): The id of the client doing the analysis
      E.g. with client 'uma sampling profiler', get UMASamplingProfilerAnalysis 
      entities and determine culprits using PredatorForUMASamplingProfiler.
    app_id (str): The id of the App Engine app to retrieve test cases from.
    start_date (str): Only retrieve test cases after this date (including this
      date), format '%Y-%m-%d'.
    end_date (str): Only retrieve test cases before this date (excluding this
      date), format '%Y-%m-%d'.
  Yields:
    (crash, culprit)
    crash (CrashAnalysis subclass): An entity representing one test case,
      usually triaged and labelled with the correct CL if there is one.
    culprit (Culprit): The answer produced by Predator.
  """
  crashes = crash_iterator.CachedCrashIterator(client_id, app_id,
                                               start_date=start_date,
                                               end_date=end_date)
  crashes = {crash.key.urlsafe(): crash for crash in crashes}
  for crash_id, culprit in run_predator.GetCulpritsOnRevision(
      crashes, 'HEAD', client_id, app_id).iteritems():
    crash = crashes[crash_id]
    yield crash, culprit


def GetCommitKeyFromUrl(commit_url):
  """Given the URL of a chromium commit, return the commit key."""
  PREFIXES = (
    'https://chromium.googlesource.com/chromium/src.git/+/',
    'https://chromium.googlesource.com/chromium/src/+/',
  )
  assert any(commit_url.startswith(prefix) for prefix in PREFIXES)
  return commit_url.split('/')[-1]


def IsTruePositive(correct_cl_url, suspects):  # pragma: no cover
  """Determine if this Predator result is a true positive.
  
  Args:
    correct_cl_url (str): The URL of the correct CL for this example.
    suspects (list of Suspect): The answers produced by Predator.
    
  An example is considered to be a true positive iff: the correct CL is among
  the suspects identified by Predator, and Predator assigned it a confidence
  value greater than or equal to that of any other suspect.
  """
  max_confidence = max([suspect.confidence for suspect in suspects])
  top_suspect_urls = [suspect.changelog.commit_url for suspect in
                      suspects if
                      suspect.confidence >= max_confidence]
  for suspect_url in top_suspect_urls:
    if GetCommitKeyFromUrl(correct_cl_url) == GetCommitKeyFromUrl(suspect_url):
      return True
  return False


def GradeModel(input_output_pairs):  # pragma: no cover
  """Grade the model's performance on a set of examples.
  
  Args:
    input_output_pairs (iterable of (CrashAnalysis, Culprit) pairs): A set of
      labelled examples, along with the result produced by Predator for each
      example.
  Prints:
    The number of test cases that are true positive, false positive, etc., and
    metrics like the model's precision, recall, and accuracy.
  """
  true_positives = 0
  false_positives = 0
  true_negatives = 0
  false_negatives = 0
  untriaged = 0
  unsure = 0
  total_examples = 0

  for crash, culprit in input_output_pairs:
    total_examples += 1
    if crash.suspected_cls_triage_status == triage_status.UNTRIAGED:
      untriaged += 1
      continue
    if crash.suspected_cls_triage_status == triage_status.TRIAGED_UNSURE:
      unsure += 1
      continue

    correct_cls = crash.culprit_cls
    suspects = culprit.cls

    if not correct_cls:
      if suspects:
        false_positives += 1
      else:
        true_negatives += 1
      continue

    if not suspects:
      false_negatives += 1
      continue

    # I'm assuming for now that there's only ever going to be one correct CL.
    assert len(correct_cls) == 1
    correct_cl_url = correct_cls[0]

    if IsTruePositive(correct_cl_url, suspects):
      true_positives += 1
    else:
      false_positives += 1

  def Percent(a, b):
    return (a / float(b)) * 100

  precision = Percent(true_positives, true_positives + false_positives)
  recall = Percent(true_positives, true_positives + false_negatives)
  accuracy = Percent(
      true_positives + true_negatives,
      true_positives + true_negatives + false_positives + false_negatives)

  print 'Total examples:', total_examples
  print 'True positives:', true_positives
  print 'False positives:', false_positives
  print 'True negatives:', true_negatives
  print 'False negatives', false_negatives
  print '--------'
  print 'Examples discarded:'
  print '  unsure:', unsure
  print '  untriaged:', untriaged
  print '--------'
  print 'Metrics:'
  print '  precision: %.2f%%' % precision
  print '  recall: %.2f%%' % recall
  print '  accuracy: %.2f%%' % accuracy


if __name__ == '__main__':
  argparser = argparse.ArgumentParser(
      description=('Evaluate the current version of Predator on a dataset from '
                   'App Engine. The dataset must have been manually labelled. '
                   'Computes number of true positives, false positives etc., '
                   'as well as metrics like precision and recall.'))

  argparser.add_argument(
      '--client',
      '-c',
      default=CrashClient.UMA_SAMPLING_PROFILER,
      help=('The name of the client to run. '
            'Possible values are: %s, %s, %s, %s.' %
            (CrashClient.CRACAS, CrashClient.FRACAS, CrashClient.CLUSTERFUZZ,
             CrashClient.UMA_SAMPLING_PROFILER)))

  argparser.add_argument(
      '--app',
      '-a',
      default=os.getenv('APP_ID', 'predator-for-me'),
      help=('App id of the App engine app that query needs to access. '
            'Defualts to predator-for-me. You can also set environment '
            'variable by \'export APP_ID=your-app-id\' to replace '
            'the default value.\nNOTE, only appspot app ids are supported, '
            'the app_id of googleplex app will have access issues '
            'due to internal proxy. '))

  argparser.add_argument(
      '--since',
      '-s',
      default=_A_YEAR_AGO,
      help=('Query data since this date (including this date). '
            'The date should be in YYYY-MM-DD format (e.g. 2015-09-31), '
            'defaults to a year ago.'))

  argparser.add_argument(
      '--until',
      '-u',
      default=_TODAY,
      help=('Query data until this date (not including this date). '
            'Should be in YYYY-MM-DD format (e.g. 2015-09-31), '
            'defaults to today.'))

  args = argparser.parse_args()

  examples = RunModelOnTestSet(args.client, args.app, args.since, args.until)
  GradeModel(examples)
