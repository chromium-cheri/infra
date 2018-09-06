"""List likely false-positive flake analyses"""
import datetime
import json
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
# Active script for Findit production.
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from infra_api_clients.swarming import swarming_util
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model import result_status
from services import try_job as try_job_service
from waterfall import build_util

_HTTP_CLIENT = FinditHttpClient()
DEFAULT_WINDOW = datetime.timedelta(days=7)
STABLE_PASS_RATE = .999
BARELY_FLAKY_PASS_RATE = .949


def GetRecentFlakeAnalysesWithCulprit(
    window_start=datetime.datetime.now() - DEFAULT_WINDOW):
  """Gets all untriaged flake analyses with a culprit in the given window."""
  return MasterFlakeAnalysis.query(
      MasterFlakeAnalysis.result_status == result_status.FOUND_UNTRIAGED,
      MasterFlakeAnalysis.request_time > window_start)


def GetSuspiciousFlakeAnalyses():
  """Gets flake analyses that are suspicious.

  Suspicious analyses are those that:
   - Have a culprit that has low flakiness.
   - Are not yet triaged.
  """
  for analysis in GetRecentFlakeAnalysesWithCulprit():
    culprit_datapoint, previous_datapoint = GetCulpritAndPreviousDataPoints(
        analysis)
    if (previous_datapoint.pass_rate >= STABLE_PASS_RATE and
        culprit_datapoint.pass_rate >= BARELY_FLAKY_PASS_RATE):
      yield (analysis, previous_datapoint, culprit_datapoint)
  return


def GetCulpritAndPreviousDataPoints(analysis):
  """Gets the culprit datapoint and the one preceding it."""
  culprit_cp = ndb.Key(
      urlsafe=analysis.culprit_urlsafe_key).get().commit_position
  data_points = sorted(analysis.data_points, key=lambda x: x.commit_position)
  for i in range(len(data_points) - 1):
    if data_points[i + 1].commit_position == culprit_cp:
      return data_points[i + 1], data_points[i]
  return None, None


def GenerateExperiments():
  """Iterate over suspicious analyses and create an experiment for each.

  This is meant to work with the experiment triggering and collecting scripts in
  https://chromium-review.googlesource.com/c/infra/infra/+/1180589
  """
  for analysis, stable_datapoint, flaky_datapoint in GetSuspiciousFlakeAnalyses(
  ):
    dimensions = try_job_service.GetTrybotDimensions(analysis.master_name,
                                                     analysis.builder_name)
    for i in range(len(dimensions)):
      if dimensions[i].startswith('pool:'):
        # Regardless what pool the task was originally triggered on, we better
        # trigger its experiment on the public Chrome pool.
        dimensions[i]='pool:Chrome'
        break
    stable_swarming_task_request = swarming_util.GetSwarmingTaskRequest(
        'chromium-swarm.appspot.com', stable_datapoint.task_ids[0],
        _HTTP_CLIENT)
    args = stable_swarming_task_request.properties.extra_args.ToSerializable(
    )
    flaky_swarming_task_request = swarming_util.GetSwarmingTaskRequest(
        'chromium-swarm.appspot.com', flaky_datapoint.task_ids[0], _HTTP_CLIENT)
    for i in range(len(args)):
      if args[i].startswith('--gtest_repeat='):
        args[i] = '--gtest_repeat=%d'
        break
    yield {
        'repeats_per_task':
            1,
        'task_count':
            430,
        'dimensions':
            ','.join(dimensions),
        'master_name':
            analysis.master_name,
        'builder_name':
            analysis.builder_name,
        'build_number':
            analysis.build_number,
        'bug':
            analysis.bug_id,
        'analysis_key':
            analysis.key.urlsafe(),
        'rows': [{
            'isolate_hash':
                stable_swarming_task_request.properties.inputs_ref.isolated,
            'expected_stable':
                True,
        }, {
            'isolate_hash':
                flaky_swarming_task_request.properties.inputs_ref.isolated,
            'expected_stable':
                False,
        }],
        'additional_args_template':
            ' '.join(args),
        'name':
            '%s-%d-%s' % (_Normalize(
                analysis.builder_name), analysis.build_number,
                          _Normalize(analysis.test_name)),
    }


def _Normalize(s):
  result = ''
  for c in s:
    if ('a' <= c <= 'z' or 'A' <= c <= 'Z' or '0' <= c <= '9'):
      result += c
  # Keep name manageable.
  return result[:8]


def main():
  """Save each experiment in its file if it doesn't yet exist."""
  count = 20
  for experiment in GenerateExperiments():
    count -= 1
    file_name = 'experiment-%s.json' % experiment['name']
    if not os.path.isfile(file_name):
      json.dump(
          experiment, open(file_name, 'w'), indent=4, separators=(',', ': '))
    if count <= 0:
      break


if __name__ == '__main__':
  sys.exit(main())
