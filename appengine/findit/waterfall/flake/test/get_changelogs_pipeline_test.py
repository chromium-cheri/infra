# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime

from testing_utils import testing

from gae_libs.pipeline_wrapper import pipeline_handlers
from waterfall.flake.get_changelogs_pipeline import GetChangelogsPipeline


R1_COMMIT_LOG = """)]}'
{
  "commit": "r1",
  "tree": "tree_rev",
  "parents": [
    "r0"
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

R1_COMMIT_LOG_URL = ('https://chromium.googlesource.com/chromium/src.git'
                     '/+/r1')
R1_COMMIT_JSON_URL = '%s?format=json' % R1_COMMIT_LOG_URL


class GetChangelogsPipelineTest(testing.AppengineTestCase):
  app_module = pipeline_handlers._APP

  def testGetChangelogsPipeline(self):
    with self.mock_urlfetch() as urlfetch:
      urlfetch.register_handler(R1_COMMIT_JSON_URL, R1_COMMIT_LOG)

    blame_list = ['r1']

    expected_change_logs = {
        'r1': {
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
                R1_COMMIT_LOG_URL,
            'code_review_url':
                None,
            'revision':
                'r1',
            'reverted_revision':
                None,
            'review_server_host':
                None,
            'review_change_id':
                None,
        }
    }

    pipeline = GetChangelogsPipeline()
    change_logs = pipeline.run(blame_list)
    self.assertEqual(expected_change_logs, change_logs)
