# Copyright 2008 Google Inc.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""App Engine data model (schema) definition for Rietveld."""

import collections
import datetime
import json
import logging
import re

from google.appengine.ext import ndb

class Issue(ndb.Model):
  """The major top-level entity.

  It has one or more PatchSets as its descendants.
  """

  subject = ndb.StringProperty(required=True)
  description = ndb.TextProperty()
  project = ndb.StringProperty()
  #: in Subversion - repository path (URL) for files in patch set
  base = ndb.StringProperty()
  target_ref = ndb.StringProperty()
  repo_guid = ndb.StringProperty()
  created = ndb.DateTimeProperty(auto_now_add=True)
  modified = ndb.DateTimeProperty(auto_now=True)
  reviewers = ndb.StringProperty(repeated=True)
  required_reviewers = ndb.StringProperty(repeated=True)
  all_required_reviewers_approved = ndb.BooleanProperty(default=True)
  cc = ndb.StringProperty(repeated=True)
  closed = ndb.BooleanProperty(default=False)
  private = ndb.BooleanProperty(default=False)
  n_comments = ndb.IntegerProperty()
  commit = ndb.BooleanProperty(default=False)
  cq_dry_run = ndb.BooleanProperty(default=False)
  cq_dry_run_last_triggered_by = ndb.StringProperty()

  # NOTE: Use num_messages instead of using n_messages_sent directly.
  n_messages_sent = ndb.IntegerProperty()

  # List of emails that this issue has updates for.
  updates_for = ndb.StringProperty(repeated=True)

  # JSON: {reviewer_email -> [bool|None]}
  reviewer_approval = ndb.TextProperty()

  # Approvers to notify by email if a new patchset is uploaded after their LGTM
  # and the CQ bit is checked.
  approvers_to_notify = ndb.StringProperty(repeated=True)

  # JSON: {reviewer_email -> int}
  draft_count_by_user = ndb.TextProperty()


SINCE = datetime.datetime(2016, 9, 1)


def get_since(since):
  assert isinstance(since, datetime.datetime)
  cursor = None
  more = True
  ret = []
  while more:
    more_issues, cursor, more = Issue.query().filter(
        Issue.created > since).fetch_page(
        1000, start_cursor=cursor)
    print 'got %d more issues' % len(more_issues)
    ret += more_issues
  return ret


def group_projects(issues):
  ret = collections.defaultdict(list)
  for i in issues:
    if i.project:
      ret[i.project].append(i)
    else:
      ret[None].append(i)
  return ret


def count_repos(issues):
  ret = collections.defaultdict(int)
  repo_re = re.compile(r'Committed: (.*)[=/][0-9a-f]{40}')
  for i in issues:
    for l in reversed(i.description.splitlines()):
      m = repo_re.match(l)
      if m:
        ret[m.group(1)] += 1
        break
    else:
      ret[None] += 1
  return ret


def group_guids(issues):
  ret = collections.defaultdict(list)
  for i in issues:
    if i.repo_guid:
      ret[i.repo_guid].append(i)
    else:
      ret[None].append(i)
  return ret


def clean_guid(guid):
  if guid.endswith('.git'):
    guid = guid[:-len('.git')]
  guid.replace('git@github.com:', 'https://github.com/')
  return guid


def clean_base(base):
  if '@' in base:
    base = base.split('@', 1)[0]
  if base.endswith('.git'):
    base = base[:-len('.git')]
  return base


def count_multikey(issues):
  ret = collections.defaultdict(int)
  for i in issues:
    key = '%s %s %s' % (clean_guid(i.repo_guid), clean_base(i.base), i.project)
    ret[key] += 1
  return ret


def main(since=SINCE):
  issues = get_since(since)
  counts = count_multikey(issues)
  with open('external_issues.json', 'w') as f:
    json.dump(counts, f, indent=2, separators=(',', ': '), sort_keys=True)
  print json.dumps(counts, f, indent=2, separators=(',', ': '), sort_keys=True)
  return issues
