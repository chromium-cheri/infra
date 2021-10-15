import mock
from datetime import datetime
import time

from google.appengine.ext import ndb

import addzerotosummary

from model.code_coverage import GitilesCommit
from model.code_coverage import SummaryCoverageData
from waterfall.test.wf_testcase import WaterfallTestCase


class AddZeroToSummaryTest(WaterfallTestCase):

  def test(self):
    server_host = 'chromium.googlesource.com'
    project = 'chromium/src'
    ref = 'refs/heads/main'
    revision = '99999'
    data_type = 'dirs'
    path = '//dir/'
    bucket = 'coverage'
    builder = 'linux-code-coverage'
    data = {
        'dirs': [],
        'files': [],
        'summaries': [{
            'covered': 1,
            'total': 1,
            'name': 'region'
        }, {
            'covered': 1,
            'total': 1,
            'name': 'function'
        }, {
            'covered': 1,
            'total': 1,
            'name': 'line'
        }],
        'path': '//dir/',
    }

    legacy_id = '%s$%s$%s$%s$%s$%s$%s$%s' % (
        server_host, project, ref, revision, data_type, path, bucket, builder)
    dir_coverage_data = SummaryCoverageData(
        id=legacy_id,
        gitiles_commit=GitilesCommit(
            server_host=server_host,
            project=project,
            ref=ref,
            revision=revision),
        data_type=data_type,
        path=path,
        bucket=bucket,
        builder=builder,
        data=data)
    dir_coverage_data.put()

    addzerotosummary.main()

    fetched_reports = SummaryCoverageData.query().fetch()
    self.assertEqual(1, len(fetched_reports))
    actual = fetched_reports[0]
    self.assertEqual(actual.key.id(), '%s$0' % dir_coverage_data.key.id())
    self.assertEqual(actual.gitiles_commit, dir_coverage_data.gitiles_commit)
    self.assertEqual(actual.data_type, dir_coverage_data.data_type)
    self.assertEqual(actual.path, dir_coverage_data.path)
    self.assertEqual(actual.bucket, dir_coverage_data.bucket)
    self.assertEqual(actual.builder, dir_coverage_data.builder)
    self.assertEqual(actual.data, dir_coverage_data.data)
    self.assertEqual(actual.modifier_id, 0)
