import mock
from datetime import datetime
import time

from google.appengine.ext import ndb

import addzerotopostsubmit

from model.code_coverage import DependencyRepository
from model.code_coverage import GitilesCommit
from model.code_coverage import PostsubmitReport
from waterfall.test.wf_testcase import WaterfallTestCase


class AddZeroToPostsubmitTest(WaterfallTestCase):

  def test(self):
    server_host = 'chromium.googlesource.com'
    project = 'chromium/src'
    ref = 'refs/heads/main'
    revision = '99999'
    bucket = 'coverage'
    builder = 'linux-code-coverage'
    commit_position = 100
    commit_timestamp = datetime(2018, 1, 1)

    manifest = [
        DependencyRepository(
            path='//src',
            server_host='chromium.googlesource.com',
            project='chromium/src.git',
            revision='88888')
    ]

    summary_metrics = [{
        'covered': 1,
        'total': 2,
        'name': 'region'
    }, {
        'covered': 1,
        'total': 2,
        'name': 'function'
    }, {
        'covered': 1,
        'total': 2,
        'name': 'line'
    }]

    build_id = 123456789
    visible = True
    legacy_id = '%s$%s$%s$%s$%s$%s' % (server_host, project, ref, revision,
                                       bucket, builder)
    report = PostsubmitReport(
        id=legacy_id,
        gitiles_commit=GitilesCommit(
            server_host=server_host,
            project=project,
            ref=ref,
            revision=revision),
        bucket=bucket,
        builder=builder,
        commit_position=commit_position,
        commit_timestamp=commit_timestamp,
        manifest=manifest,
        summary_metrics=summary_metrics,
        build_id=build_id,
        visible=visible)
    report.put()

    addzerotopostsubmit.main()

    fetched_reports = PostsubmitReport.query().fetch()
    self.assertEqual(1, len(fetched_reports))
    actual = fetched_reports[0]
    self.assertEqual(actual.key.id(), '%s$0' % report.key.id())
    self.assertEqual(actual.gitiles_commit, report.gitiles_commit)
    self.assertEqual(actual.commit_position, report.commit_position)
    self.assertEqual(actual.commit_timestamp, report.commit_timestamp)
    self.assertEqual(actual.bucket, report.bucket)
    self.assertEqual(actual.builder, report.builder)
    self.assertEqual(actual.manifest, report.manifest)
    self.assertEqual(actual.summary_metrics, report.summary_metrics)
    self.assertEqual(actual.build_id, report.build_id)
    self.assertEqual(actual.visible, report.visible)
    self.assertEqual(actual.modifier_id, 0)
