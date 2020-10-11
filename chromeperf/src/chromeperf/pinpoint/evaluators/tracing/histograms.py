# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import math
import re

from chromeperf.pinpoint.evaluators.tracing import reserved_infos

# This should be equal to sys.float_info.max, but that value might differ
# between platforms, whereas ECMA Script specifies this value for all platforms.
# The specific value should not matter in normal practice.
JS_MAX_VALUE = 1.7976931348623157e+308
UNIT_NAMES = [
    'ms',
    'msBestFitFormat',
    'tsMs',
    'n%',
    'sizeInBytes',
    'bytesPerSecond',
    'J',  # Joule
    'W',  # Watt
    'A',  # Ampere
    'Ah',  # Ampere-hours
    'V',  # Volt
    'Hz',  # Hertz
    'unitless',
    'count',
    'sigma',
]


class Histogram(object):
    def __init__(self, name, unit, bin_boundaries=None):
        assert unit in UNIT_NAMES, f'Unrecognized unit {unit}'
        self._name = name
        self._diagnostics = dict()
        self._running = None
        self._sample_values = []
        self._unit = unit

    @property
    def unit(self):
        return self._unit

    @property
    def running(self):
        return self._running

    @property
    def sample_values(self):
        return self._sample_values

    @property
    def name(self):
        return self._name

    @property
    def diagnostics(self):
        return self._diagnostics

    @staticmethod
    def FromDict(dct, shared_diagnostics):
        hist = Histogram(dct['name'], dct['unit'])
        if 'diagnostics' in dct:
            for name, value in dct['diagnostics'].items():
                if name == 'tagmap':
                    continue
                if isinstance(value, str):
                    hist._diagnostics[name] = shared_diagnostics.get(value)
                else:
                    hist._diagnostics[name] = value.get('values')
        if 'running' in dct:
            hist._running = RunningStatistics.FromDict(dct['running'])
        if 'sampleValues' in dct:
            hist._sample_values = dct['sampleValues']
        return hist


class HistogramSet(object):
    def __init__(self, histograms=()):
        self._histograms = set()
        self._shared_diagnostics_by_guid = {}
        for hist in histograms:
            self.AddHistogram(hist)

    def AddHistogram(self, hist, diagnostics=None):
        if diagnostics:
            for name, diag in diagnostics.items():
                hist.diagnostics[name] = diag

        self._histograms.add(hist)

    def __len__(self):
        return len(self._histograms)

    def __iter__(self):
        for hist in self._histograms:
            yield hist

    def ImportDicts(self, dicts):
        self._shared_diagnostics = {
            d.get('guid'): d.get('values')
            for d in dicts if d.get('type') == 'GenericSet'
        }
        for d in dicts:
            if 'type' not in d:
                hist = Histogram.FromDict(d, self._shared_diagnostics)
                self.AddHistogram(hist)


class RunningStatistics(object):
    __slots__ = ('_count', '_mean', '_max', '_min', '_sum', '_variance',
                 '_meanlogs')

    def __init__(self):
        self._count = 0
        self._mean = 0.0
        self._max = -JS_MAX_VALUE
        self._min = JS_MAX_VALUE
        self._sum = 0.0
        self._variance = 0.0
        # Mean of logarithms of samples, or None if any samples were <= 0.
        self._meanlogs = 0.0

    @property
    def count(self):
        return self._count

    @property
    def geometric_mean(self):
        if self._meanlogs is None:
            return None
        return math.exp(self._meanlogs)

    @property
    def mean(self):
        if self._count == 0:
            return None
        return self._mean

    @property
    def max(self):
        return self._max

    @property
    def min(self):
        return self._min

    @property
    def sum(self):
        return self._sum

    # This returns the variance of the samples after Bessel's correction has
    # been applied.
    @property
    def variance(self):
        if self.count == 0 or self._variance is None:
            return None
        if self.count == 1:
            return 0
        return self._variance / (self.count - 1)

    # This returns the standard deviation of the samples after Bessel's
    # correction has been applied.
    @property
    def stddev(self):
        if self.count == 0 or self._variance is None:
            return None
        return math.sqrt(self.variance)

    @staticmethod
    def FromDict(dct):
        result = RunningStatistics()
        if len(dct) != 7:
            return result

        def AsFloatOrNone(x):
            if x is None:
                return x
            return float(x)

        [
            result._count,
            result._max,
            result._meanlogs,
            result._mean,
            result._min,
            result._sum,
            result._variance,
        ] = [int(dct[0])] + [AsFloatOrNone(x) for x in dct[1:]]
        return result


def escape_name(name):
    """Escapes a trace name so it can be stored in a row.

  Args:
    name: A string representing a name.

  Returns:
    An escaped version of the name.
  """
    return re.sub(r'[\:|=/#&,]', '_', name)


def compute_test_path(hist, ignore_grouping_label=False):
    # If a Histogram represents a summary across multiple stories, then its
    # 'stories' diagnostic will contain the names of all of the stories.
    # If a Histogram is not a summary, then its 'stories' diagnostic will contain
    # the singular name of its story.
    is_summary = list(
        hist.diagnostics.get(reserved_infos.SUMMARY_KEYS.name, []))

    grouping_label = get_grouping_label_from_histogram(
        hist) if not ignore_grouping_label else None

    story_name = hist.diagnostics.get(reserved_infos.STORIES.name)
    if story_name and len(story_name) == 1:
        story_name = story_name[0]
    else:
        story_name = None
    return compute_test_path_from_components(
        hist.name,
        grouping_label=grouping_label,
        story_name=story_name,
        is_summary=is_summary,
    )


def compute_test_path_from_components(
    hist_name,
    grouping_label=None,
    story_name=None,
    is_summary=None,
    needs_escape=True,
):
    path = hist_name or ''

    if grouping_label and (not is_summary
                           or reserved_infos.STORY_TAGS.name in is_summary):
        path += '/' + grouping_label

    if story_name and not is_summary:
        if needs_escape:
            escaped_story_name = escape_name(story_name)
            path += '/' + escaped_story_name
        else:
            path += '/' + story_name

    return path


def get_grouping_label_from_histogram(hist):
    tags = hist.diagnostics.get(reserved_infos.STORY_TAGS.name) or []
    tags_to_use = [t.split(':') for t in tags if ':' in t]
    return '_'.join(v for _, v in sorted(tags_to_use))
