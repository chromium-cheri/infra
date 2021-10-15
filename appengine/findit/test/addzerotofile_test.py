import mock
from datetime import datetime
import time

from google.appengine.ext import ndb

import addzerotofile

from model.code_coverage import GitilesCommit
from model.code_coverage import FileCoverageData
from waterfall.test.wf_testcase import WaterfallTestCase


class AddZeroToFileTest(WaterfallTestCase):

  def test(self):
    server_host = 'chromium.googlesource.com'
    project = 'chromium/src'
    ref = 'refs/heads/main'
    revision = '99999'
    path = '//dir/test.cc'
    bucket = 'coverage'
    builder = 'linux-code-coverage'
    data = {
        'path': '//dir/test.cc',
        'lines': [{
            'count': 100,
            'first': 1,
            'last': 5,
        }],
        'timestamp': 1357,
        'revision': '12345'
    }
    legacy_id = '%s$%s$%s$%s$%s$%s$%s' % (server_host, project, ref, revision,
                                          path, bucket, builder)
    file_coverage_data = FileCoverageData(
        id=legacy_id,
        gitiles_commit=GitilesCommit(
            server_host=server_host,
            project=project,
            ref=ref,
            revision=revision),
        path=path,
        bucket=bucket,
        builder=builder,
        data=data)
    file_coverage_data.put()

    addzerotofile.main()

    file_coverage_data.modifier_id = 0

    fetched_reports = FileCoverageData.query().fetch()
    self.assertEqual(1, len(fetched_reports))
    actual = fetched_reports[0]
    self.assertEqual(actual, file_coverage_data)
