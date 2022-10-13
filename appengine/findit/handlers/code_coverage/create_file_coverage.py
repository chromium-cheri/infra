# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.from datetime import datetime

import json
import logging
from collections import defaultdict

from google.appengine.ext import ndb
from google.protobuf.field_mask_pb2 import FieldMask

from common.findit_http_client import FinditHttpClient
from common.waterfall.buildbucket_client import GetV2Build
from gae_libs.handlers.base_handler import BaseHandler, Permission
from handlers.code_coverage import utils
from model.code_coverage import FileCoverageByAuthor

_CHROMIUM_SERVER_HOST = 'chromium.googlesource.com'
_CHROMIUM_PROJECT = 'chromium/src'
_EXPONENTIAL_BACKOFF_LIMIT_SECONDS = 2048


def _GetLLVMCoverageData(gs_path):  # pragma: no cover.
  """Returns the raw LLVM coverage data from the given GS path.

  Args:
    gs_path (str): Path to the file, in the format /bucket/object.

  Returns:
    json_data (dict):  A mapping from file_name to coverage info per line,
              where value is another mapping from line number to a boolean
              indicating if the line is covered or not.
  """
  logging.info('Fetching data from %s', gs_path)
  content = utils.GetFileContentFromGs(gs_path)
  assert content, 'Failed to fetch raw coverage json data from %s' % gs_path
  data = json.loads(content)
  del content  # Explicitly release memory.

  lines_coverage_per_file = {}
  for file_data in data.get('data', [{'files': []}])[0]['files']:
    file_name = file_data['filename']
    line_coverage = utils.ExtractLineCoverageFromLlvmData(file_data['segments'])
    lines_coverage_per_file[file_name] = line_coverage

  del data  # Explicitly release memory.
  logging.info('Finished extracting line coverage from raw llvm data')

  return lines_coverage_per_file


def _FlushEntriesToDatastore(entries, total, last=False):
  # Flush the data in a batch and release memory.
  if len(entries) < 100 and not (last and entries):
    return entries, total

  ndb.put_multi(entries)
  total += len(entries)
  logging.info('Dumped %d coverage data entries', total)

  return [], total


def _FetchBlamelistForFile(commit, file_name):
  """Returns blamelist for a file at a given commit

  Returns a list, where each element is a dict which looks like below:
    {
      "start": 1,
      "count": 10,
      "path": "abc/myfile.cc",
      "commit": "4d164bb06345c0aee71d39f1c3affbda327c23e8",
      "author": {
        "name": "John Doe",
        "email": "johndoe@google.com",
        "time": "2021-03-24 06:52:40"
      }
    }

  """
  query = 'https://%s/%s/+blame/%s/%s?format=json' % (
      _CHROMIUM_SERVER_HOST, _CHROMIUM_PROJECT, commit, file_name)
  status_code, response, _ = FinditHttpClient().Get(query)
  wait_sec = 1
  # short term qps exceeded, retry with exponential backoff
  while status_code == 429 and wait_sec < _EXPONENTIAL_BACKOFF_LIMIT_SECONDS:
    wait_sec *= 2
    time.sleep(wait_sec)
    status_code, response, _ = FinditHttpClient().Get(query)
  if status_code != 200:
    logging.error('Failed to fetch blamelist for file %s. Status code %d',
                  file_name, status_code)
  # Remove XSSI magic prefix
  if response.startswith(')]}\''):
    response = response[4:]
  response = json.loads(response)
  return response['regions']


class CreateFileCoverageMetrics(BaseHandler):
  """Experimental code to test design of new code coverage tool."""
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    build_id = int(self.request.get('build_id'))
    coverage_json_shard_index = int(
        self.request.get('coverage_json_shard_index'))
    build = GetV2Build(
        build_id,
        fields=FieldMask(paths=['id', 'output.properties', 'input', 'builder']))

    # Convert the Struct to standard dict, to use .get, .iteritems etc.
    properties = dict(build.output.properties.items())
    gs_bucket = properties.get('coverage_gs_bucket')
    gs_metadata_dirs = properties.get('coverage_metadata_gs_paths')
    mimic_builder_names = properties.get('mimic_builder_names')

    for gs_metadata_dir, mimic_builder_name in zip(gs_metadata_dirs,
                                                   mimic_builder_names):
      full_gs_metadata_dir = '/%s/%s' % (gs_bucket, gs_metadata_dir)
      coverage_json_path = '%s/coverage%d.json' % (full_gs_metadata_dir,
                                                   coverage_json_shard_index)
      line_coverage_per_file = _GetLLVMCoverageData(coverage_json_path)
      entities = []
      total = 0
      for file_name, lines_coverage in line_coverage_per_file.items():
        blame_list = _FetchBlamelistForFile(build.input.gitiles_commit.id,
                                            file_name)
        author_coverage = defaultdict(lambda: {'total': 0, 'covered': 0})
        for blame in blame_list:
          for line_number in range(blame['start'],
                                   blame['start'] + blame['count']):
            if line_number in lines_coverage:
              author_coverage[blame['author']['email']]['total'] += 1
              if lines_coverage[line_number]:
                author_coverage[blame['author']['email']]['covered'] += 1
        for author, coverage in author_coverage.items():
          entity = FileCoverageByAuthor.Create(
              server_host=build.input.gitiles_commit.host,
              project=build.input.gitiles_commit.project,
              ref=build.input.gitiles_commit.ref,
              revision=build.input.gitiles_commit.id,
              bucket=build.builder.bucket,
              builder=mimic_builder_name,
              path='//' + file_name,
              author=author,
              total_lines=coverage['total'],
              covered_lines=coverage['covered'])
          entities.append(entity)
          entities, total = _FlushEntriesToDatastore(
              entities, total, last=False)

      _FlushEntriesToDatastore(entities, total, last=True)

    return {'return_code': 200}
