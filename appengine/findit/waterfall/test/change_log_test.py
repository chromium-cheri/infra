# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from testing_utils import testing

from waterfall import change_log

REV1_COMMIT_LOG = """)]}'
{
  "commit": "rev1",
  "tree": "tree_rev",
  "parents": [
    "rev0"
  ],
  "author": {
    "name": "someone@chromium.org",
    "email": "someone@chromium.org",
    "time": "Wed Jun 11 19:35:32 2014"
  },
  "committer": {
    "name": "someone@chromium.org",
    "email": "someone@chromium.org",
    "time": "Wed Jun 11 19:35:32 2014"
  },
  "message": "Cr-Commit-Position: refs/heads/master@{#175976}",
  "tree_diff": [
    {
      "type": "add",
      "old_id": "id1",
      "old_mode": 33188,
      "old_path": "/dev/null",
      "new_id": "id2",
      "new_mode": 33188,
      "new_path": "added_file.js"
    }
  ]
}
"""

REV1_COMMIT_LOG_URL = ('https://chromium.googlesource.com/chromium/src.git'
                       '/+/rev1')
REV1_COMMIT_JSON_URL = '%s?format=json' % REV1_COMMIT_LOG_URL


class ChangeLogTest(testing.AppengineTestCase):

  def testPullChangelogs(self):
    with self.mock_urlfetch() as urlfetch:
      urlfetch.register_handler(REV1_COMMIT_JSON_URL, REV1_COMMIT_LOG)

    failure_info = {
        'failed': True,
        'chromium_revision': 'rev1',
        'builds': {
            '999': {
                'blame_list': ['rev1']
            }
        }
    }

    expected_change_logs = {
        'rev1': {
            'author': {
                'name':
                    'someone@chromium.org',
                'email':
                    'someone@chromium.org',
                'time':
                    datetime.strptime('Wed Jun 11 19:35:32 2014',
                                      '%a %b %d %H:%M:%S %Y'),
            },
            'committer': {
                'name':
                    'someone@chromium.org',
                'email':
                    'someone@chromium.org',
                'time':
                    datetime.strptime('Wed Jun 11 19:35:32 2014',
                                      '%a %b %d %H:%M:%S %Y'),
            },
            'message':
                'Cr-Commit-Position: refs/heads/master@{#175976}',
            'commit_position':
                175976,
            'touched_files': [{
                'new_path': 'added_file.js',
                'change_type': 'add',
                'old_path': '/dev/null'
            }],
            'commit_url':
                REV1_COMMIT_LOG_URL,
            'code_review_url':
                None,
            'revision':
                'rev1',
            'reverted_revision':
                None,
            'review_server_host':
                None,
            'review_change_id':
                None,
        }
    }

    self.assertEqual(expected_change_logs,
                     change_log.PullChangeLogs(failure_info))

  def testPullChangeLogsException(self):
    with self.mock_urlfetch() as urlfetch:
      urlfetch.register_handler(REV1_COMMIT_JSON_URL, """)]}\'\n{}""")

    failure_info = {
        'failed': True,
        'chromium_revision': 'rev1',
        'builds': {
            '999': {
                'blame_list': ['rev1']
            }
        }
    }

    with self.assertRaises(Exception):
      change_log.PullChangeLogs(failure_info)
