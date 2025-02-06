import unittest

from analysis import gerrit
from google.appengine.ext import ndb
import mock


HOSTNAME = 'chromium-review.googlesource.com'
CHANGE_ID_TO_REVERT = 'I234567890123456789012345678901234567890'
SHORT_CHANGE_ID = 'I7c1811882cf59c1dc55018926edb6d35295c53b8'
REVERT_CHANGE_ID = 'project~main~%s' % SHORT_CHANGE_ID
REVISION = '404d1697dca23824bc1130061a5bd2be4e073922'


class GerritTestCase(unittest.TestCase):

  #   def setUp(self):
  #     super(GerritTestCase, self).setUp()
  #     self.mock(gerrit, 'fetch_data_async', mock.Mock())

  def test_rollback_change(self):
    with mock.patch(
        'analysis.gerrit.fetch_data_async'
    ) as mock_fetch_data_async:
      req_path = '/changes/%s/revert' % (CHANGE_ID_TO_REVERT)
      change_reponse = {
          'id': REVERT_CHANGE_ID,
          'project': 'project',
          'branch': 'main',
          'hashtags': [],
          'change_id': SHORT_CHANGE_ID,
          'subject': 'My change',
          'status': 'NEW',
          'created': '2014-10-17 18:24:39.193000000',
          'updated': '2014-10-17 20:44:48.338000000',
          'mergeable': True,
          'insertions': 10,
          'deletions': 11,
          '_sortkey': '0030833c0002bff9',
          '_number': 180217,
          'owner': {
              'name': 'John Doe',
          },
          'current_revision': REVISION,
          'revisions': {
              REVISION: {
                  '_number': 1,
                  'fetch': {
                      'http': {
                          'url': (
                              'https://chromium.googlesource.com/html-office'
                          ),
                          'ref': 'refs/changes/80/123/1',
                      }
                  },
              },
          },
      }

      mock_fetch_data_async.return_value = ndb.Future()
      mock_fetch_data_async.return_value.set_result(change_reponse)

      change = gerrit.rollback_change(HOSTNAME, CHANGE_ID_TO_REVERT)

      # gerrit.fetch_data_async.assert_called_with(
      #     HOSTNAME, req_path, params={'o': 'ALL_REVISIONS'}
      # )
      self.assertEqual(change, change_reponse)
      self.assertIsNotNone(change)
      self.assertEqual(change.get('change_id'), SHORT_CHANGE_ID)
      self.assertEqual(change.get('branch'), 'main')
      self.assertEqual(change.get('project'), 'project')
      self.assertEqual(change.get('_number'), 180217)
      mock_fetch_data_async.assert_called_once_with(
          HOSTNAME, req_path
      )
