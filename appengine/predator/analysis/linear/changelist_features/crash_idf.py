# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from collections import defaultdict
import logging
import math
import os
import re

from analysis.linear.feature import Feature
from analysis.linear.feature import FeatureValue
from analysis.linear.feature import LinearlyScaled


def LogRegressNomalize(value):
  value_exp = math.exp(value)
  return value_exp/(value_exp + 1)


def ComputeIdf(document_num, total_document_num):
  return math.log(total_document_num / (1 + document_num))


class CrashIdfFeature(Feature):
  """Returns the minimum frame index scaled between -inf and 0.

  That is, the normal-domain value is scaled linearly between 0 and 1,
  but since we want to return a log-domain value we take the logarithm
  of that (hence -inf to 0). This ensures that when a suspect has a
  linearly-scaled value of 0 (aka log-scaled value of -inf) we absolutely
  refuse to blame that suspect. This heuristic behavior is intended. Before
  changing it to be less aggressive about refusing to blame the suspect,
  we should delta test to be sure the new heuristic acts as indented.

  When the actual minimum frame index is zero, we return the log-domain
  value 0 (aka normal-domain value of 1). When the suspect has no frames or
  the actual minimum frame index is greater than the ``max_frame_index``,
  we return the log-domain value -inf (aka normal-domain value of 0). In
  between we scale the normal-domain values linearly, which means the
  log-domain values are scaled exponentially.
  """
  def __init__(self, document_num_getter, total_document_num_getter):
    """
    Args:
      max_frame_index (int): An upper bound on the minimum frame index
        to consider.
    """
    self._document_num_getter = document_num_getter
    self._total_document_num_getter = total_document_num_getter

  @property
  def name(self):
    return 'CrashIdf'

  def __call__(self, report):
    """The minimum ``StackFrame.index`` across all files and stacks.

    Args:
      report (CrashReport): the crash report being analyzed.

    Returns:
      A function from ``Suspect`` to the idf of a crash.
    """
    def FeatureValueGivenReport(suspect, matches):  # pylint: disable=W0613
      """Computes ``FeatureValue`` for a suspect.

      Args:
        suspect (Suspect): The suspected changelog and some meta information
          about it.
        matches(dict): Dict mapping crashed group(CrashedFile, CrashedDirectory)
          to a list of ``Match``s representing all frames and all touched files
          matched in the same crashed group(same crashed file or crashed
          directory).

      Returns:
        The ``FeatureValue`` of this feature.
      """
      if not matches:
        return FeatureValue(name=self.name,
                            value=0,
                            reason=None,
                            changed_files=None)

      def GetMaxIdfInMatches(matches):
        frames = [frame_info.frame for match in matches.itervalues()
                  for frame_info in match.frame_infos]
        max_idf = 0
        max_idf_file_path = None

        for frame in frames:
          file_path = os.path.join(frame.dep_path, frame.file_path)
          idf = ComputeIdf(self._document_num_getter(file_path),
                           self._total_document_num_getter())
          if idf > max_idf:
            max_idf = idf
            max_idf_file_path = file_path

        return max_idf, max_idf_file_path

      logging.info('Computing crash idf feature')
      max_idf, max_idf_file_path = GetMaxIdfInMatches(matches)
      value = LogRegressNomalize(max_idf)
      reason = 'Frame with highest idf (%.3f) - %s' % (
          value, os.path.basename(max_idf_file_path))

      return FeatureValue(self.name, value, reason, None)

    return FeatureValueGivenReport
