# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from common.waterfall import failure_type
from gae_libs import pipelines
from libs import analysis_status
from libs import structured_object
from libs import time_util
from model import entity_util
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from services import culprit_action
from services import gerrit
from services.flake_failure import culprit_util
from services.flake_failure import flake_analysis_util
from services.parameters import CreateRevertCLParameters
from services.parameters import SubmitRevertCLParameters


class CreateAndSubmitRevertInput(structured_object.StructuredObject):
  analysis_urlsafe_key = basestring
  build_id = basestring


class CreateAndSubmitRevertPipeline(pipelines.SynchronousPipeline):
  """Creates and submits a revert for a test flake."""

  input_type = CreateAndSubmitRevertInput
  output_type = bool

  def OnAbort(self, parameters):
    culprit_util.AbortCreateAndSubmitRevert(parameters, self.pipeline_id)

  def RunImpl(self, parameters):
    return culprit_util.CreateAndSubmitRevert(parameters, self.pipeline_id)
