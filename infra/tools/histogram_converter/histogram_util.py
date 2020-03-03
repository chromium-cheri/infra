# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Upload data to the chrome perf dashboard via add_histograms endpoint."""
import copy
import enum
import json
import logging
import os
import zlib


# Something is probably needed to get catapult into the $PATH
import catapult_path_fix  # pylint: disable=unused-import


from catapult.tracing.tracing.value import histogram
from catapult.tracing.tracing.value import histogram_set
from catapult.tracing.tracing.value.diagnostics import generic_set
from catapult.tracing.tracing.value.diagnostics import reserved_infos

CHROME_PERF_ENDPOINT = 'https://chromeperf.appspot.com/add_histograms'


class ImprovementDirection(enum.Enum):
  DEFAULT = 1
  BIGGER_IS_BETTER = 2
  SMALLER_IS_BETTER = 3

BIGGER_IS_BETTER = ImprovementDirection.BIGGER_IS_BETTER
SMALLER_IS_BETTER = ImprovementDirection.SMALLER_IS_BETTER

def parse_histograms(body):
  """Parse chart data from a Chart JSON object and reformat it to histograms.

  The files to be ingested are in the same format as a Chart JSON object's
  chart_data subfield, which contains the payload data without the headers.
  Args:
    body: parsed json object in the format of Chart JSON["chart_data"].

  Raises:
    RuntimeError: input data contains standard deviation section.
  Returns:
    list of histograms.
  """
  stats = []
  for metric, story in body.items():
    for story_name, story_desc in story.items():
      units = story_desc['units'].strip()
      if 'std' in story_desc:
        logging.warning('std is not supported, specify list of values instead.')

      if 'value' in story_desc:
        values = [story_desc['value']]
      else:
        values = list(story_desc['values'])

      improvement_direction = ImprovementDirection.DEFAULT
      if 'improvement_direction' in story_desc:
        if story_desc['improvement_direction'] == 'bigger_is_better':
          improvement_direction = BIGGER_IS_BETTER
        elif story_desc['improvement_direction'] == 'smaller_is_better':
          improvement_direction = SMALLER_IS_BETTER
      if 'higher_is_better' in story_desc:
        if story_desc['higher_is_better']:
          improvement_direction = BIGGER_IS_BETTER
        else:
          improvement_direction = SMALLER_IS_BETTER

      new_metric, new_units, new_values = fix_units(metric, units, values)
      h = build_histogram(new_metric, story_name, new_units, new_values,
                          improvement_direction)
      stats.append(h)
  return stats


def fix_units(metric_name, units, values):
  """Fix units and metric name with values if required.

  Args:
    metric_name: origin metric name
    units: raw trimmed units
    values: origin values

  Returns:
    (metric_name, units, values) triple with fixed content
  """
  if units == 'bps':
    return metric_name, 'bytesPerSecond', [v / 8.0 for v in values]
  elif units == 'dB':
    return metric_name + '_dB', 'unitless', values
  elif units == 'fps':
    return metric_name + '_fps', 'Hz', values
  elif units == 'frames':
    return metric_name, 'count', values
  elif units == 'ms':
    return metric_name, 'msBestFitFormat', values
  elif units == '%':
    return metric_name + '_%', 'unitless', values
  else:
    return metric_name, units, values


def build_histogram(metric_name, story_name, units, values,
                    improvement_direction):
  """Build histogram. Uses unitless for unsupported units."""
  if units not in histogram.UNIT_NAMES:
    logging.warning('Unsupported unit %r will be replaced by \'unitless\'',
                    units)
    units = 'unitless'
  if improvement_direction is BIGGER_IS_BETTER:
    units = units + '_biggerIsBetter'
  elif improvement_direction is SMALLER_IS_BETTER:
    units = units + '_smallerIsBetter'
  h = histogram.Histogram(metric_name, units,
                          histogram.HistogramBinBoundaries.SINGULAR)
  h.diagnostics[reserved_infos.STORIES.name] = generic_set.GenericSet(
      [story_name])
  h.CustomizeSummaryOptions({
      'std': False,
      'avg': False,
      'count': False,
      'max': False,
      'min': False,
      'sum': False
  })
  for v in values:
    h.AddSample(v)
  return h

def convert_chart_to_histogramset(filename):
  with open(filename) as f:
    j = json.load(f)
  body = j['chart_data']['charts']
  new_body = parse_histograms(body)
  header = j
  del header['chart_data']['charts']
  hs = stats_to_histogram_set_object(
      new_body, versions=header['versions'],
      master=header['master'], bot=header['bot'],
      test_suite=header['chart_data']['benchmark_name'])
  upload_raw(hs)


def stats_to_histogram_set_object(
    stats, master=None, bot=None, test_suite=None):
  """Converts a dict of stats into a list of points with additional info.

  Args:
    stats: A list of histograms to upload.
    master: Buildbot master name.
    bot: Bot name as it will show up in the perf dashboard.
    test_suite: Top-level identifier of the test for Chrome perf dashboard.
    versions: data on versions of various code during the test

  Returns:
    A histogram set object suitable for uploading to the Chrome perf dashboard.
  """
  if not bot:
    raise ValueError('The argument "bot" is required.')
  if not test_suite:
    raise ValueError('The argument "test_suite" is required.')

  # POINT_ID is set to avoid setting CHROMIUM_COMMIT_POS
  # (see add_histograms.py) in the catapult code).
  common_diagnostics = {
      reserved_infos.MASTERS: master,
      reserved_infos.BOTS: bot,
      reserved_infos.POINT_ID: ???,
      reserved_infos.BENCHMARKS: test_suite,
  }

  hs = histogram_set.HistogramSet()
  for h in stats:
    hs.AddHistogram(h)

  for k, v in common_diagnostics.items():
    hs.AddSharedDiagnosticToAllHistograms(k.name, generic_set.GenericSet([v]))

  return hs


def upload_raw(data, session, endpoint=CHROME_PERF_ENDPOINT):
  """Upload a serialized JSON string to Chrome perf dashboard."""
  if not isinstance(data, bytes):
    data = data.encode()
  resp = session.post(endpoint, data=zlib.compress(data))
  if resp.status_code != 200:
    logging.error('HTTP error response: %s', resp.text)
  else:
    logging.info('Data uploaded. Response: %s: %s; %s', resp.status_code,
                 resp.reason, resp.text)
  resp.raise_for_status()
  return resp
