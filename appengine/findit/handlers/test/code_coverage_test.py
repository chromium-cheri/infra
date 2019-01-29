# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import mock
import webapp2

from google.appengine.ext import ndb

from gae_libs.handlers.base_handler import BaseHandler
from handlers import code_coverage
from libs.gitiles.gitiles_repository import GitilesRepository
from model.code_coverage import DependencyRepository
from model.code_coverage import FileCoverageData
from model.code_coverage import PostsubmitReport
from model.code_coverage import PresubmitCoverageData
from model.code_coverage import SummaryCoverageData
from waterfall.test.wf_testcase import WaterfallTestCase


def _GetTestCoverageSummaryMetric():
  """Returns a sample coverage summary metric for testing purpose."""
  return [{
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


class FetchSourceFileTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/coverage/task/fetch-source-file', code_coverage.FetchSourceFile),
  ],
                                       debug=True)

  @mock.patch.object(code_coverage, '_WriteFileContentToGs')
  @mock.patch.object(GitilesRepository, 'GetSource', return_value='test')
  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  def testFetchSourceFile(self, mocked_is_request_from_appself,
                          mocked_gitiles_get_source, mocked_write_to_gs):
    root_repo_host = 'chromium.googlesource.com'
    root_repo_project = 'chromium/src'
    root_repo_ref = 'refs/heads/master'
    root_repo_revision = 'aaaaa'
    path = '//v8/src/dir/file.cc'
    revision = 'bbbbb'

    manifest = [
        DependencyRepository(
            path='//v8/',
            server_host='chromium.googlesource.com',
            project='v8/v8.git')
    ]
    report = PostsubmitReport.Create(
        server_host=root_repo_host,
        project=root_repo_project,
        ref=root_repo_ref,
        revision=root_repo_revision,
        commit_position=600,
        commit_timestamp=datetime.datetime(2018, 1, 1),
        manifest=manifest,
        summary_metrics=_GetTestCoverageSummaryMetric(),
        build_id=123456789,
        visible=True)
    report.put()

    request_url = '/coverage/task/fetch-source-file'
    params = {
        'report_key': report.key.urlsafe(),
        'path': path,
        'revision': revision
    }
    response = self.test_app.post(request_url, params=params)

    mocked_is_request_from_appself.assert_called()
    self.assertEqual(200, response.status_int)

    # Gitiles should fetch the revision of last_updated_revision instead of
    # root_repo_revision and the path should be relative to //v8/.
    mocked_gitiles_get_source.assert_called_with('src/dir/file.cc', 'bbbbb')

    mocked_write_to_gs.assert_called_with(
        ('/source-files-for-coverage/chromium.googlesource.com/v8/v8.git/'
         'src/dir/file.cc/bbbbb'), 'test')


class ProcessCodeCoverageDataTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/coverage/task/process-data/.*', code_coverage.ProcessCodeCoverageData),
  ],
                                       debug=True)

  @mock.patch.object(code_coverage, '_GetValidatedData')
  @mock.patch.object(code_coverage, 'GetV2Build')
  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  def testProcessCLPatchData(self, mocked_is_request_from_appself,
                             mocked_get_build, mocked_get_validated_data):
    build = mock.MagicMock()
    build.builder.project = 'chromium'
    build.builder.bucket = 'try'
    build.builder.builder = 'linux-coverage-rel'
    build.output.properties.items.return_value = [
        ('coverage_gs_bucket', 'code-coverage-data'),
        ('coverage_metadata_gs_path',
         ('presubmit/chromium-review.googlesource.com/138000/4/try/'
          'linux-coverage-rel/123456789/metadata'))
    ]
    build.input.gerrit_changes = [
        mock.Mock(
            host='chromium-review.googlesource.com', change=138000, patchset=4)
    ]
    mocked_get_build.return_value = build

    coverage_data = {
        'dirs':
            None,
        'files': [{
            'path': '//dir/test.cc',
            'lines': [{
                'count': 100,
                'first': 1,
                'last': 2,
            }],
            'total_lines': 2
        }],
        'summaries':
            None,
        'components':
            None,
    }
    mocked_get_validated_data.return_value = coverage_data

    request_url = '/coverage/task/process-data/build/123456789'
    response = self.test_app.post(request_url)
    mocked_is_request_from_appself.assert_called()
    self.assertEqual(200, response.status_int)

    mocked_get_validated_data.assert_called_with(
        'https://storage.googleapis.com/code-coverage-data/presubmit/'
        'chromium-review.googlesource.com/138000/4/try/linux-coverage-rel/'
        '123456789/metadata/all.json.gz')

    expected_entity = PresubmitCoverageData.Create(
        server_host='chromium-review.googlesource.com',
        change=138000,
        patchset=4,
        data=coverage_data['files'])
    fetched_entities = PresubmitCoverageData.query().fetch()
    self.assertEqual(1, len(fetched_entities))
    self.assertEqual(expected_entity, fetched_entities[0])

  @mock.patch.object(code_coverage.ProcessCodeCoverageData,
                     '_FetchAndSaveFileIfNecessary')
  @mock.patch.object(code_coverage, '_RetrieveManifest')
  @mock.patch.object(code_coverage.CachedGitilesRepository, 'GetChangeLog')
  @mock.patch.object(code_coverage, '_GetValidatedData')
  @mock.patch.object(code_coverage, 'GetV2Build')
  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  def testProcessFullRepoData(self, mocked_is_request_from_appself,
                              mocked_get_build, mocked_get_validated_data,
                              mocked_get_change_log, mocked_retrieve_manifest,
                              mocked_fetch_file):
    build = mock.MagicMock()
    build.builder.project = 'chrome'
    build.builder.bucket = 'coverage'
    build.builder.builder = 'linux-code-coverage'
    build.input.gitiles_commit = mock.Mock(
        host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        id='aaaaa')
    mocked_get_build.return_value = build

    change_log = mock.Mock()
    change_log.commit_position = 1
    change_log.committer.time = datetime.datetime(2017, 1, 1)
    mocked_get_change_log.return_value = change_log

    manifest = [
        DependencyRepository(
            path='//v8/',
            server_host='chromium.googlesource.com',
            project='v8/v8.git')
    ]
    mocked_retrieve_manifest.return_value = manifest

    all_coverage_data = {
        'dirs': [{
            'path':
                '//dir/',
            'dirs': [],
            'files': [{
                'path': '//dir/test.cc',
                'name': 'test.cc',
                'summaries': _GetTestCoverageSummaryMetric()
            }],
            'summaries':
                _GetTestCoverageSummaryMetric()
        }],
        'file_shards': ['file_coverage/files1.json.gz'],
        'summaries':
            _GetTestCoverageSummaryMetric(),
        'components': [{
            'path':
                'Components>Test',
            'dirs': [{
                'path': '//dir/',
                'name': 'dir/',
                'summaries': _GetTestCoverageSummaryMetric()
            }],
            'summaries':
                _GetTestCoverageSummaryMetric()
        }],
    }

    file_shard_coverage_data = {
        'files': [{
            'path': '//dir/test.cc',
            'revision': 'bbbbb',
            'lines': [{
                'count': 100,
                'last': 2,
                'first': 1
            }],
            'total_lines': 2,
            'timestamp': '140000'
        }]
    }

    mocked_get_validated_data.side_effect = [
        all_coverage_data, file_shard_coverage_data
    ]

    request_url = '/coverage/task/process-data/build/123456789'
    response = self.test_app.post(request_url)
    mocked_is_request_from_appself.assert_called()
    self.assertEqual(200, response.status_int)

    expected_report = PostsubmitReport.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='aaaaa',
        commit_position=1,
        commit_timestamp=datetime.datetime(2017, 1, 1),
        manifest=manifest,
        summary_metrics=_GetTestCoverageSummaryMetric(),
        build_id=123456789,
        visible=True)

    mocked_fetch_file.assert_called_with(expected_report, '//dir/test.cc',
                                         'bbbbb')

    fetched_reports = PostsubmitReport.query().fetch()
    self.assertEqual(1, len(fetched_reports))
    self.assertEqual(expected_report, fetched_reports[0])

    expected_file_coverage_data = FileCoverageData.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='bbbbb',
        path='//dir/test.cc',
        data={
            'path': '//dir/test.cc',
            'revision': 'bbbbb',
            'lines': [{
                'count': 100,
                'last': 2,
                'first': 1
            }],
            'total_lines': 2,
            'timestamp': '140000'
        })
    fetched_file_coverage_data = FileCoverageData.query().fetch()
    self.assertEqual(1, len(fetched_file_coverage_data))
    self.assertEqual(expected_file_coverage_data, fetched_file_coverage_data[0])

    expected_dir_coverage_data = SummaryCoverageData.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='aaaaa',
        data_type='dirs',
        path='//dir/',
        data={
            'dirs': [],
            'path':
                '//dir/',
            'summaries':
                _GetTestCoverageSummaryMetric(),
            'files': [{
                'path': '//dir/test.cc',
                'name': 'test.cc',
                'summaries': _GetTestCoverageSummaryMetric()
            }]
        })
    expected_component_coverage_data = SummaryCoverageData.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='aaaaa',
        data_type='components',
        path='Components>Test',
        data={
            'dirs': [{
                'path': '//dir/',
                'name': 'dir/',
                'summaries': _GetTestCoverageSummaryMetric()
            }],
            'path':
                'Components>Test',
            'summaries':
                _GetTestCoverageSummaryMetric()
        })
    expected_root_component_coverage_data = SummaryCoverageData.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='aaaaa',
        data_type='components',
        path='>>',
        data={
            'dirs': [{
                'path': 'Components>Test',
                'name': 'Components>Test',
                'summaries': _GetTestCoverageSummaryMetric()
            }],
            'path':
                '>>'
        })
    fetched_summary_coverage_data = SummaryCoverageData.query().fetch()
    self.assertListEqual([
        expected_dir_coverage_data, expected_root_component_coverage_data,
        expected_component_coverage_data
    ], fetched_summary_coverage_data)


class ServeCodeCoverageDataTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/coverage/api/coverage-data', code_coverage.ServeCodeCoverageData),
      ('.*/coverage', code_coverage.ServeCodeCoverageData),
      ('.*/coverage/component', code_coverage.ServeCodeCoverageData),
      ('.*/coverage/dir', code_coverage.ServeCodeCoverageData),
      ('.*/coverage/file', code_coverage.ServeCodeCoverageData),
  ],
                                       debug=True)

  def testServeCLPatchCoverageData(self):
    self.UpdateUnitTestConfigSettings('code_coverage_settings',
                                      {'serve_presubmit_coverage_data': True})

    host = 'chromium-review.googlesource.com'
    project = 'chromium/src'
    change = 138000
    patchset = 4
    data = [{
        'path': '//dir/test.cc',
        'lines': [{
            'count': 100,
            'first': 1,
            'last': 2,
        }],
        'total_lines': 2
    }]
    PresubmitCoverageData.Create(
        server_host=host, change=change, patchset=patchset, data=data).put()

    request_url = (
        '/coverage/api/coverage-data?host=%s&project=%s&change=%s&patchset=%s'
    ) % (host, project, change, patchset)
    response = self.test_app.get(request_url)

    expected_response_body = json.dumps({
        'project': 'chromium/src',
        'host': 'chromium-review.googlesource.com',
        'data': {
            'files': [{
                'path': 'dir/test.cc',
                'lines': [{
                    'count': 100,
                    'line': 1
                }, {
                    'count': 100,
                    'line': 2
                }]
            }]
        },
        'patchset': '4',
        'change': '138000'
    })
    self.assertEqual(expected_response_body, response.body)

  def testServeFullRepoProjectView(self):
    host = 'chromium.googlesource.com'
    project = 'chromium/src'

    expected_report = PostsubmitReport.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='aaaaa',
        commit_position=1,
        commit_timestamp=datetime.datetime(2017, 1, 1),
        manifest=manifest,
        summary_metrics=_GetTestCoverageSummaryMetric(),
        build_id=123456789,
        visible=True)

    request_url = (
        '/p/chromium/coverage?host=%s&project=%s'
    ) % (host, project)
    response = self.test_app.get(request_url)
