# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import base64
import logging
import datetime

from google.appengine.ext import ndb
from gae_libs.pipelines import GeneratorPipeline
from libs import time_util
from libs.structured_object import StructuredObject

from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_analysis_request import FlakeAnalysisRequest
from model.flake.flake_culprit import FlakeCulprit

from services.flake_failure import issue_tracking_service

from waterfall.flake import flake_constants
from waterfall.flake import triggering_sources


class DetermineIsolatedShaForCommitPositionPipelineInputObject(
    StructuredObject):
  analysis_urlsafe_key = unicode
  desired_commit_position = int


class DetermineIsolatedShaForCommitPositionPipeline(GeneratorPipeline):

  input_type = DetermineIsolatedShaForCommitPositionPipelineInputObject

  def RunImpl(self, input_object):
    """Determines the Isolated sha to run in swarming given a commit position.

    Maps a commit position to the nearest containing build that the analysis has
    not yet analyzed and return's that build's sha. If no build is available,
    such as both adjacent builds before and after the requested commit
    position, then a try job will be triggered to compile at that revision to
    generate the sha to return.
    """
    analysis = ndb.Key(urlsafe=input_object.analysis_urlsafe_key).get()
    assert analysis
