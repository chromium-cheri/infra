from collections import defaultdict
from datetime import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
sys.path.insert(1, 'first_party')
sys.path.insert(1, 'third_party')
sys.path.insert(
    1, '/usr/local/google/home/liaoyuke/infra_chromium/infra/appengine_module')
sys.path.insert(1, '/usr/local/google/home/liaoyuke/infra_chromium/infra/luci/client/third_party')
from local_libs import remote_api

from common.waterfall import failure_type
from libs import analysis_status
from model.wf_analysis import WfAnalysis
from model.wf_try_job import WfTryJob
from monorail_api import Issue
from monorail_api import IssueTrackerAPI
from googleapiclient.errors import HttpError


def GetBugsFiledByTryFlakes():
  query = 'reporter:chromium-try-flakes@appspot.gserviceaccount.com'
  issue_tracker_api = IssueTrackerAPI('chromium', use_staging=False)
  issues = issue_tracker_api.getIssues(query)
  print len(issues)

def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')
  GetBugsFiledByTryFlakes()

if __name__ == '__main__':
  main()
