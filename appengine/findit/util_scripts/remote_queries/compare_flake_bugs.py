from collections import defaultdict
import datetime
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


import pickle


def QueryBugsFiledByTryFlakes():
  remote_api.EnableRemoteApi(app_id='findit-for-me')
  query = 'reporter:chromium-try-flakes@appspot.gserviceaccount.com'
  issue_tracker_api = IssueTrackerAPI('chromium', use_staging=False)
  issues = issue_tracker_api.getIssues(query)
  return issues

def GetBugsFiledByTryFlakes():
  ctf_issues_file_name = 'ctf_issues_dump.txt'

  ctf_issues = None
  if os.path.exists(ctf_issues_file_name):
    with open(ctf_issues_file_name) as f:
      ctf_issues = pickle.load(f)
  else:
    ctf_issues = QueryBugsFiledByTryFlakes()
    with open(ctf_issues_file_name, 'w') as f:
      pickle.dump(ctf_issues, f)

  return ctf_issues

def QueryBugsFiledByFindit():
  remote_api.EnableRemoteApi(app_id='findit-for-me-staging')
  query = 'label:test-findit-detected'
  issue_tracker_api = IssueTrackerAPI('chromium', use_staging=True)
  issues = issue_tracker_api.getIssues(query)
  return issues

def GetBugsFiledByFindit():
  findit_issues_file_name = 'findit_issues_dump.txt'

  findit_issues = None
  if os.path.exists(findit_issues_file_name):
    with open(findit_issues_file_name) as f:
      findit_issues = pickle.load(f)
  else:
    findit_issues = QueryBugsFiledByFindit()
    with open(findit_issues_file_name, 'w') as f:
      pickle.dump(findit_issues, f)

  return findit_issues


def FilterIssuesCreatedPastWeek(issues):
  utc_now = datetime.datetime.utcnow()
  utc_one_week_ago = utc_now - datetime.timedelta(days=2)
  return [issue for issue in issues if issue.created > utc_one_week_ago]


def main():
  ctf_issues = GetBugsFiledByTryFlakes()
  findit_issues = GetBugsFiledByFindit()

  ctf_issues = FilterIssuesCreatedPastWeek(ctf_issues)
  findit_issues = FilterIssuesCreatedPastWeek(findit_issues)
  print len(ctf_issues)
  print len(findit_issues)



if __name__ == '__main__':
  main()
