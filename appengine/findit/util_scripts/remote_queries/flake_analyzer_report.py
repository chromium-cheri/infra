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
from services.code_coverage import code_coverage_util

from model.code_coverage import PresubmitCoverageData
x = PresubmitCoverageData.Get('chromium-review.googlesource.com', 1369647, 9)
print code_coverage_util.RebasePresubmitCoverageDataBetweenPatchsets(
    'chromium-review.googlesource.com', 'chromium/src', 1369647, 9, 11, x.data)
