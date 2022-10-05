# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.from datetime import datetime

import json
import logging

from common.waterfall.buildbucket_client import GetV2Build
from handlers.code_coverage import utils


def _GetLLVMCoverageData(gs_path):  # pragma: no cover.
  """Returns the raw LLVM coverage data from the given GS path.

  Args:
    gs_path (str): Path to the file, in the format /bucket/object.

  Returns:
    json_data (dict): the json data of the file pointed by the given GS url, or
        None if the data can't be retrieved.
  """
  logging.info('Fetching data from %s', gs_path)
  content = utils.GetFileContentFromGs(gs_path)
  assert content, 'Failed to fetch raw coverage json data from %s' % gs_path
  data = json.loads(content)
  del content  # Explicitly release memory.

  lines_coverage_per_file = {}
  for file_data in data.get('data',[{'files':[]}])[0]['files']:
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

class CreateFileCoverageMetrics(BaseHandler):
  """Experimental code to test design of new code coverage tool."""
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    build_id = int(self.request.get('build_id'))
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
      coverage_json_path = '%s/coverage.json' % full_gs_metadata_dir
      line_coverage_per_file = _GetLLVMCoverageData(coverage_json_path)

      entities = []
      total = 0
      for file_name, _ in line_coverage_per_file.items():
        entity = FileCoverageByAuthor.Create(
          server_host = build.input.gitiles_commit.host,
          project = build.input.gitiles_commit.project,
          ref = build.input.gitiles_commit.ref,
          revision = build.input.gitiles_commit.revision,
          bucket = build.builder.bucket,
          builder = mimic_builder_name,
          path = file_name,
          author = 'pasthana@google.com',
          total_lines = 100,
          covered_lines = 50)
        entities.append(entity)
        entities, total = _FlushEntriesToDatastore(entities, total, last=False)
      _FlushEntriesToDatastore(entities, total, last=True)


    return {'return_code': 200}