# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Checks grouping for compile failures."""

from collections import defaultdict
from datetime import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
sys.path.insert(1, 'third_party')
sys.path.insert(
    1, '/usr/local/google/home/liaoyuke/infra_chrome/infra/appengine_module')
from local_libs import remote_api

from common.waterfall import failure_type
from libs import analysis_status
from model.wf_analysis import WfAnalysis
from model.wf_try_job import WfTryJob
from services.flake_detection import detect_flakes


def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me-staging')
  detect_flakes.QueryAndStoreFlakes()


if __name__ == '__main__':
  main()
