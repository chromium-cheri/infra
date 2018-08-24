# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Updates a flake analysis' data points with incoming pass rate information."""

from google.appengine.ext import ndb

from dto.flakiness import Flakiness
from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject
from services.flake_failure import data_point_util


class SavePostAnalysisDataPointInput(StructuredObject):
  # The urlsafe-key to the analysis to update.
  analysis_urlsafe_key = basestring

  # The flakiness rate with which to create a data point with.
  flakiness = Flakiness


class SavePostAnalysisDataPointPipeline(GeneratorPipeline):
  """Updates a MasterFlakeAnalysis' post-analysis data points."""

  input_type = SavePostAnalysisDataPointInput

  def RunImpl(self, parameters):
    """Adds a DataPoint to a MasterFlakeAnalysis' post-analysis data points."""
    analysis_urlsafe_key = parameters.analysis_urlsafe_key
    analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
    assert analysis, 'Analysis unexpectedly missing!'

    flakiness = parameters.flakiness
    data_point = data_point_util.ConvertFlakinessToDataPoint(flakiness)
    analysis.post_analysis_data_points.append(data_point)
    analysis.put()
