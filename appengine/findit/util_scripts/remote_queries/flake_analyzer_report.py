import os
import sys

# Append paths so that dependencies would work.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
_FIRST_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'first_party')
sys.path.insert(0, _FINDIT_DIR)
sys.path.insert(0, _THIRD_PARTY_DIR)
sys.path.insert(0, _FIRST_PARTY_DIR)

# Activate script as findit prod.
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

# Add imports below.
import datetime
import textwrap

from libs import analysis_status
from model.flake.analysis.master_flake_analysis import MasterFlakeAnalysis
from services import bigquery_helper

import endpoint_api
endpoint_api._GetFlakeInfo(
    'chromium', 'try', 'win10_chromium_x64_rel_ng',
    'interactive_ui_tests (with patch) on Windows-10-15063',
    'OmniboxApiTest.OnInputEntered')
