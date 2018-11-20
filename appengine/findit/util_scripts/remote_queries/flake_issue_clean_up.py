from collections import defaultdict
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)

from local_libs import remote_api

from google.appengine.ext import ndb

from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue


def _GetAllFlakeIssueInfo():
  more = True
  cursor = None
  old_issues = {}
  issues_by_key = defaultdict(dict)

  while more:
    issues, cursor, more = FlakeIssue.query().fetch_page(
        500, start_cursor=cursor)

    for issue in issues:
      key_pair = (issue.monorail_project, issue.issue_id)
      old_issues[issue.key] = key_pair
      total_num = issues_by_key.get(key_pair, {}).get('total_num', 0) + 1
      if (issues_by_key.get(key_pair) and
          (not issue.last_updated_time_by_flake_detection or
           issues_by_key[key_pair]['last_updated_time'] >=
           issue.last_updated_time_by_flake_detection)):
        # If found a stale duplicated issue, just increase the total_num of
        # entities of the same issue.
        issues_by_key[key_pair]['total_num'] += 1
        continue

      # A new or more current issue is found.
      issues_by_key[key_pair] = {
          'last_updated_time': issue.last_updated_time_by_flake_detection,
          'total_num': total_num
      }
  return old_issues, issues_by_key


def _CreateNewFlakeIssues(issues_by_key):
  for key_pair, issue_data in issues_by_key.iteritems():
    monorail_project, issue_id = key_pair
    new_issue = FlakeIssue.Create(monorail_project, issue_id)
    new_issue.last_updated_time_by_flake_detection = issue_data[
        'last_updated_time']
    new_issue.put()
    issue_data['new_key'] = new_issue.key


def _UpdateAllFlakes(old_issues, issues_by_key):
  for old_issue_key, issue_key_pair in old_issues.iteritems():
    flakes = Flake.query(Flake.flake_issue_key == old_issue_key).fetch()
    if not flakes:
      continue

    new_key = issues_by_key.get(issue_key_pair, {}).get('new_key')
    for flake in flakes:
      # For now each flake should have different flake_issue.
      flake.flake_issue_key = new_key
      flake.put()


def _DeleteOldFlakeIssues(old_issues):
  ndb.delete_multi(old_issues.keys())


def main():
  remote_api.EnableFinditRemoteApi()

  old_issues, issues_by_key = _GetAllFlakeIssueInfo()
  _CreateNewFlakeIssues(issues_by_key)
  _UpdateAllFlakes(old_issues, issues_by_key)
  _DeleteOldFlakeIssues(old_issues)


if __name__ == '__main__':
  main()
