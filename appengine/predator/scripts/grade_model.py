# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import itertools
import os
import sys

_ROOT_DIR = os.path.realpath(os.path.join(os.path.dirname(__file__),
                                          os.path.pardir))
_FIRST_PARTY_DIR = os.path.join(_ROOT_DIR, 'first_party')
sys.path.insert(1, _FIRST_PARTY_DIR)

from local_libs import script_util

script_util.SetUpSystemPaths(_ROOT_DIR)

_DEFAULT_APP_ID = 'predator-for-me'

from analysis.type_enums import CrashClient
from app.common.model import triage_status
from collections import namedtuple
from local_libs import remote_api
from scripts.delta_test import delta_test
from scripts import run_predator

SummaryStats = namedtuple(
    'SummaryStats',
    ['total_examples',
     'true_positives', 'true_negatives', 'false_positives', 'false_negatives',
     'untriaged', 'unsure'])


def RunModelOnTestSet(client_id, app_id, testset_path):  # pragma: no cover
  """Get pairs of (CrashAnalysis, list<Suspect>) for a set of test cases.

  Args:
    client_id (CrashClient enum value): The id of the client doing the analysis
      E.g. if the client is CrashClient.UMA_SAMPLING_PROFILER, get 
      UMASamplingProfilerAnalysis entities and determine culprits using 
      PredatorForUMASamplingProfiler.
    app_id (str): The id of the App Engine app to retrieve test cases from.
    testset_path (str): Path to the csv file storing the testset - i.e. a list
      of URLs of *Analysis entities. To generate a testset like this, use the
      update-testset.py script.
  Returns:
    List of (crash, cls) pairs:
      crash (CrashAnalysis subclass): An entity representing one test case,
        usually triaged and labelled with the correct CL if there is one.
      cls (list of Suspect): The suspects produced by Predator.
  """
  crashes = delta_test.ReadCrashesFromCsvTestset(testset_path)
  culprits = run_predator.GetCulpritsOnRevision(crashes, 'HEAD', client_id,
                                                app_id)
  return [
    (crashes[crash_id], culprit.cls)
    for crash_id, culprit in culprits.iteritems()
  ]


def GetCommitKeyFromUrl(commit_url):
  """Given the URL of a chromium commit, return the commit key."""
  PREFIXES = (
    'https://chromium.googlesource.com/chromium/src.git/+/',
    'https://chromium.googlesource.com/chromium/src/+/',
  )
  assert any(commit_url.startswith(prefix) for prefix in PREFIXES)
  return commit_url.split('/')[-1]


def IsTruePositive(correct_cl_url, suspects):
  """Determine if this Predator result is a true positive.

  Args:
    correct_cl_url (str): The URL of the correct CL for this example.
    suspects (list of Suspect): The suspects produced by Predator. Must be
      non-empty.

  An example is considered to be a true positive iff: the correct CL is among
  the suspects identified by Predator, and Predator assigned it a confidence
  value greater than or equal to that of any other suspect.
  """
  max_confidence = max(suspect.confidence for suspect in suspects)
  top_suspect_urls = [suspect.changelog.commit_url
                      for suspect in suspects
                      if suspect.confidence == max_confidence]
  return any(
      GetCommitKeyFromUrl(correct_cl_url) == GetCommitKeyFromUrl(suspect_url)
      for suspect_url in top_suspect_urls)


def GradeModel(input_output_pairs):
  """Grade the model's performance on a set of examples.

  Args:
    input_output_pairs (iterable of (CrashAnalysis, list<Suspect>) pairs): A set
     of labelled examples, along with the result produced by Predator for each
     example.
  Returns:
    A SummaryStats object, detailing the result of grading the model (e.g.
      number of True Positives, False Positives etc.).
  """
  true_positives = 0
  true_negatives = 0
  false_positives = 0
  false_negatives = 0
  untriaged = 0
  unsure = 0
  total_examples = 0

  for crash, suspects in input_output_pairs:
    total_examples += 1

    if crash.suspected_cls_triage_status == triage_status.UNTRIAGED:
      untriaged += 1
      continue

    if crash.suspected_cls_triage_status == triage_status.TRIAGED_UNSURE:
      unsure += 1
      continue

    correct_cls = crash.culprit_cls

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

  return SummaryStats(
      total_examples=total_examples,
      true_positives=true_positives,
      true_negatives=true_negatives,
      false_positives=false_positives,
      false_negatives=false_negatives,
      untriaged=untriaged,
      unsure=unsure,
  )


def Percent(a, b):
  """Return the percentage of a wrt. b, or None if b == 0."""
  if b == 0:
    return None
  return (a / float(b)) * 100


# See https://en.wikipedia.org/wiki/Precision_and_recall for details on the
# following metrics.


def Precision(summary_stats):
  """The fraction of positive suggestions the model gives that are correct."""
  return Percent(summary_stats.true_positives,
                 summary_stats.true_positives + summary_stats.false_positives)


def Recall(summary_stats):
  """The fraction of positive examples that the model gets right."""
  return Percent(summary_stats.true_positives,
                 summary_stats.true_positives + summary_stats.false_negatives)


def Accuracy(summary_stats):
  """The fraction of all examples that the model gets right."""
  return Percent(
      summary_stats.true_positives + summary_stats.true_negatives,
      summary_stats.true_positives + summary_stats.true_negatives
      + summary_stats.false_positives + summary_stats.false_negatives)


def FbetaScore(summary_stats, beta=0.5):
  """A metric between 0 and 1 that balances Precision and Recall.

  Returns the metric you get if you consider Recall to be ``beta`` times as
  important as Precision.
  """
  tp = summary_stats.true_positives
  fp = summary_stats.false_positives
  fn = summary_stats.false_negatives

  return (
    ((1 + beta**2) * tp)
    / float((1 + beta**2) * tp + beta**2 * fn + fp))


def PrintMetrics(input_output_pairs):  # pragma: no cover
  """Print a series of metrics to the user about the given examples."""
  result = GradeModel(input_output_pairs)

  print 'Total input_output_pairs:', result.total_examples
  print 'True positives:', result.true_positives
  print 'False positives:', result.false_positives
  print 'True negatives:', result.true_negatives
  print 'False negatives', result.false_negatives

  if result.unsure or result.untriaged:
    print '--------'
  if result.unsure:
    print "%s unsure input_output_pairs discarded" % result.unsure
  if result.untriaged:
    print "%s untriaged input_output_pairs discarded" % result.untriaged

  print '--------'
  print 'Metrics:'
  print '  precision: %.2f%%' % Precision(result)
  print '  recall: %.2f%%' % Recall(result)
  print '  accuracy: %.2f%%' % Accuracy(result)

  print '--------'
  print 'Maximum possible values of the metrics when using a confidence '
  print 'threshold:'
  precision_threshold, max_precision = MaximizeMetricWithThreshold(
      input_output_pairs, Precision)
  print ('  Max precision is %.2f%% with a confidence threshold of %f.'
         % (max_precision, precision_threshold))
  recall_threshold, max_recall = MaximizeMetricWithThreshold(
      input_output_pairs, Recall)
  print ('  Max recall is %.2f%% with a confidence threshold of %f.'
         % (max_recall, recall_threshold))
  accuracy_threshold, max_accuracy = MaximizeMetricWithThreshold(
      input_output_pairs, Accuracy)
  print ('  Max accuracy is %.2f%% with a confidence threshold of %f.'
         % (max_accuracy, accuracy_threshold))
  f_score_threshold, max_f_score = MaximizeMetricWithThreshold(
      input_output_pairs, FbetaScore)
  print ('  Max f-beta score is %.2f with a confidence threshold of %f.'
         % (max_f_score, f_score_threshold))


def MaximizeMetricWithThreshold(input_output_pairs, metric):
  """Find the confidence threshold that maximizes this metric on these examples.

  Args:
    input_output_pairs (iterable of (CrashAnalysis, list<Suspect>) pairs): A set
      of labelled examples, along with the result produced by Predator for each
      example.
    metric (function: SummaryStats -> Number): The function to maximize.
  Returns:
    (threshold, value)
    threshold (float): The confidence threshold that maximizes the value of this
      metric on these examples.
    value: The value of the metric given this threshold.
  """
  confidences = [suspect.confidence
                 for _, suspects in input_output_pairs
                 for suspect in suspects]
  thresholds = itertools.chain([0], confidences)
  results = (
    (threshold, metric(GradeWithThreshold(input_output_pairs, threshold)))
    for threshold in thresholds
  )
  return max(results, key=lambda pair: pair[1])


def GradeWithThreshold(input_output_pairs, threshold):
  """The result of GradeModel when using a confidence threshold.

  Args:
    input_output_pairs (iterable of (CrashAnalysis, list<Suspect>) pairs): A set
      of labelled examples, along with the result produced by Predator for each
      example.
    threshold (float): The confidence threshold for considering a suspect. I.e.
      any suspect with confidence <= threshold will be discarded for the purpose
      of grading the model.
  Returns:
    A SummaryStats: The result of calling GradeModel on the given examples,
    after suspects have been filtered according to the threshold.
  """

  def FilterSuspectsBelowThreshold(suspects):
    return filter(
        lambda s: s.confidence > threshold, suspects)

  examples_with_filtered_suspects = (
    (crash, FilterSuspectsBelowThreshold(suspects))
    for crash, suspects in input_output_pairs)
  return GradeModel(examples_with_filtered_suspects)


if __name__ == '__main__':
  argparser = argparse.ArgumentParser(
      description=('Evaluate the current version of Predator on a local csv '
                   'testset. The testset must have been manually labelled. '
                   'Computes number of true positives, false positives etc., '
                   'as well as metrics like precision and recall.'))

  argparser.add_argument(
      'testset', help='The path to the csv testset to run the model on.')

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
      default=_DEFAULT_APP_ID,
      help=('App id of the App engine app that query needs to access. '
            'Defaults to %s. \nNOTE, only appspot app ids are supported, '
            'the app_id of googleplex app will have access issues '
            'due to internal proxy. ') % _DEFAULT_APP_ID)

  args = argparser.parse_args()
  remote_api.EnableRemoteApi(args.app)
  examples = RunModelOnTestSet(args.client, args.app, args.testset)
  PrintMetrics(examples)
