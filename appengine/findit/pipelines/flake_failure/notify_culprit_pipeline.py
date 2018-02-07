# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.pipelines import GeneratorPipeline
from libs.structured_object import StructuredObject


class NotifyCulpritInput(StructuredObject):
  # The urlsafe-key to the MasterFlakeAnalysis that identified the culprit.
  analysis_urlsafe_key = basestring


class NotifyCulpritPipeline(GeneratorPipeline):
  """Pipeline to notify a code review page of introduced flakiness."""

  input_type = NotifyCulpritInput

  def RunImpl(self, parameters):
    """"Sends a notification to a code review page."""
    # TODO(crbug.com/808160): Notify culprit pipeline.
    pass
