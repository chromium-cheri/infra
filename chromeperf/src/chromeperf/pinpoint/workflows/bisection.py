# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""The generic Pinpoint bisection workflow."""

import dataclasses
from typing import Optional, Tuple

from chromeperf.pinpoint import find_isolate_task_payload_pb2
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import commit as commit_module
from chromeperf.pinpoint.models import repository as repository_module
from chromeperf.pinpoint.evaluators import isolate_finder  # builder, target, bucket, change
from chromeperf.pinpoint.evaluators import result_reader  # test_options, benchmark, histogram_options, graph_json_options, mode
from chromeperf.pinpoint.evaluators import test_runner  # build_options, swarming_server, dimensions, extra_args, attempts


_ERROR_BUG_ID = 'Bug ID must be an integer.'
_ERROR_PRIORITY = 'Priority must be an integer.'


@dataclasses.dataclass
class AnalysisOptions:
    comparision_magnitude: float
    min_attempts: int
    max_attempts: int


@dataclasses.dataclass
class TaskOptions:
    build_options: isolate_finder.TaskOptions
    test_options: test_runner.TaskOptions
    read_options: result_reader.TaskOptions
    analysis_options: AnalysisOptions
    start_change: change_module.Change
    end_change: change_module.Change
    # TODO: remove pinned_patch?
    # This is slightly odd to have in the options, as it is already baked into
    # the start_change/end_change.
    pinned_patch: change_module.GerritPatch  # optional

    def MakeReadOptionsForChange(self, change):
        build_options = dataclasses.replace(self.build_options, change=change)
        test_options = dataclasses.replace(self.test_options,
                                           build_options=build_options)
        read_options = dataclasses.replace(self.read_options,
                                           test_options=test_options)
        return read_options



def create_graph(options: TaskOptions): # -> evaluator.TaskGraph
    ##  start_change = options.start_change
    ##  end_change = options.end_change
    ##  if options.pinned_change:
    ##    start_change.Update(options.pinned_change)
    ##    end_change.Update(options.pinned_change)
    ##

    # Given the start_change and end_change, we create two subgraphs that we
    # depend on from the 'find_culprit' task. This means we'll need to create
    # independent test options and build options from the template provided by
    # the caller.
    start_subgraph = result_reader.create_graph(
            options.MakeReadOptionsForChange(options.start_change))
    end_subgraph = result_reader.create_graph(
            options.MakeReadOptionsForChange(options.end_change))

    # Then we add a dependency from the 'FindCulprit' task with the payload
    # describing the options set for the performance bisection.
    payload = find_isolate_task_payload_pb2.FindIsolateTaskPayload()
    payload.start_change.CopyFrom(options.start_change.to_proto())
    payload.end_change.CopyFrom(options.end_change.to_proto())
    if options.pinned_patch:
        payload.patch.CopyFrom(options.pinned_patch.to_proto())
    payload.builder = options.build_options.builder
    payload.target = options.build_options.target
    payload.bucket = options.build_options.bucket
    encoded_payload = any_pb2.Any()
    encoded_payload.Pack(payload)

    find_culprit_task = evaluator.TaskVertex(
         id='performance_bisection',
         vertex_type='find_culprit',
         payload=encoded_payload)

    subgraph_vertices = (
            list(start_subgraph.vertices) + list(end_subgraph.vertices))
    return evaluator.TaskGraph(
            vertices=subgraph_vertices + [find_culprit_task],
            edges=list(start_subgraph.edges) + list(end_subgraph.edges) + [
                    evaluator.Dependency(from_=find_culprit_task.id, to=v.id)
                    for v in subgraph_vertices
                    if v.vertex_type == 'read_value'])


class InputValidationError(Exception):
    pass


def convert_params(params: dict, datastore_client: datastore.Client
                   ) -> TaskOptions:
    """Convert a params dict (a JSON-ish struct) to TaskOptions.

    Raises InputValidationError.
    """
    _validate_required_params(params)

    # Apply per-configuation defaults.
    if params.get('configuration'):
        # Was called _ArgumentsWithConfiguration in past
        params = _update_params_with_configuration_defaults(params, client)
        logging.debug('Updated Params: %s', params)

    # Process params that require some validation or transformation prior to use
    # in TaskOptions.
    # All other params (like 'target') are simply used as-is.
    priority = _extract_priority(params)
    bug_id, bug_project = _extract_bug_id(params)
    comparison_magnitude = _extract_comparison_magnitude(params)
    pinned_patch = _extract_patch(params)
    repository = _extract_repository(params, datastore_client)
    start_change, end_change = _extract_changes(
            params, datastore_client, repository, pinned_patch)
    bucket = params.get('bucket', 'master.tryserver.chromium.perf')

    task_options = TaskOptions(
            build_options=isolate_finder.TaskOptions(
                    builder=params.get('builder'),
                    target=params['target'],
                    bucket=bucket,
                    # change: not set here.
            ),
            test_options=test_runner.TaskOptions(
                    swarming_server=params.get('swarming_server'),
                    dimensions=params.get('dimensions'),
                    extra_args=params.get('extra_test_args'),
                    # build_options: not set here.
            ),
            read_options=result_reader.TaskOptions(
                    benchmark=params['benchmark'],
                    histogram_options=result_reader.HistogramOptions(
                        grouping_label=params.get('grouping_label'),
                        story=params.get('story'),
                        statistic=params.get('statistic'),
                        histogram_name=params.get('chart'),
                    ),
                    graph_json_options=result_reader.GraphJsonOptions(
                            chart=params.get('chart'),
                            trace=params.get('trace')),
                    mode=('histogram_sets'
                          if params['target'] in EXPERIMENTAL_TARGET_SUPPORT
                          else 'graph_json'),
                    # test_options: not set here.
            ),
            analysis_options=AnalysisOptions(
                    comparison_magnitude=comparison_magnitude,
                    min_attempts=10,
                    max_attempts=60,
            ),
            start_change=start_change,
            end_change=end_change,
            pinned_change=pinned_patch,
    )
    return task_options



# TODO: update to be called _update_params_with_configuration_defaults, and not
# rely on ndb objects.
def _update_params_with_configuration_defaults(datastore_client, original_arguments):
#def _ArgumentsWithConfiguration(datastore_client, original_arguments):
  # "configuration" is a special argument that maps to a list of preset
  # arguments. Pull any arguments from the specified "configuration", if any.
  new_arguments = original_arguments.copy()

  configuration = original_arguments.get('configuration')
  if configuration:
    try:
      # TODO: bot_configurations needs to come from somewhere.
      default_arguments = bot_configurations.Get(configuration)
    except ValueError:
      # Reraise with a clearer message.
      raise ValueError("Bot Config: %s doesn't exist." % configuration)
    logging.info('Bot Config: %s', default_arguments)

    if default_arguments:
      for k, v in list(default_arguments.items()):
        # We special-case the extra_test_args argument to be additive, so that
        # we can respect the value set in bot_configurations in addition to
        # those provided from the UI.
        if k == 'extra_test_args':
          # First, parse whatever is already there. We'll canonicalise the
          # inputs as a JSON list of strings.
          provided_args = new_arguments.get('extra_test_args', '')
          extra_test_args = []
          if provided_args:
            try:
              extra_test_args = json.loads(provided_args)
            except ValueError:
              extra_test_args = shlex.split(provided_args)

          try:
            configured_args = json.loads(v)
          except ValueError:
            configured_args = shlex.split(v)

          new_arguments['extra_test_args'] = json.dumps(extra_test_args +
                                                        configured_args)
        else:
          new_arguments.setdefault(k, v)

  return new_arguments


# Functions to extract (and validate) parameters

def _extract_bug_id(params) -> Tuple[Optional[int], str]:
    bug_id = params.get('bug_id')
    project = params.get('project', 'chromium')
    if not bug_id:
        return None, project

    try:
        # TODO(dberris): Figure out a way to check the issue tracker if the project
        # is valid at creation time. That might involve a user credential check, so
        # we might need to update the scopes we're asking for. For now trust that
        # the inputs are valid.
        return int(bug_id), project
    except ValueError:
        raise InputValidationError(_ERROR_BUG_ID)



def _extract_priority(params) -> Optional[int]:
    priority = params.get('priority')
    if not priority:
        return None

    try:
        return int(priority)
    except ValueError:
        raise InputValidationError(_ERROR_PRIORITY)


def _extract_repository(params, datastore_client) -> repository_module.Repository:
    """Returns short name of repository extracted from 'repository' param.

    The 'repository' param may be a short name or a repository URL.
    """
    repository = params['repository']

    if repository.startswith('https://'):
        return repository_module.Repository.FromUrl(datastore_client,
                                                    repository)

    try:
        repository_module.Repository.FromName(datastore_client, repository)
    except KeyError as e:
        raise InputValidationError(str(e))


def _extract_changes(params, datastore_client,
                     repository: repository_module.Repository,
                     patch: Optional[change_module.GerritPatch]
                     ) -> Tuple[change_module.Change, change_module.Change]:

    commit_1 = commit_module.Commit.MakeValidated(
            datastore_client, repository, params['start_git_hash'])
    commit_2 = commit_module.Commit.MakeValidated(
            datastore_client, repository, params['end_git_hash'])

    # If we find a patch in the request, this means we want to apply it even to
    # the start commit.
    change_1 = change.Change(commits=(commit_1,), patch=patch)
    change_2 = change.Change(commits=(commit_2,), patch=patch)

    return change_1, change_2


def _extract_patch(params) -> Optional[change_module.GerritPatch]:
    patch_data = params.get('patch')
    if patch_data:
        return change.GerritPatch.FromData(patch_data)
    return None


def _extract_comparison_magnitude(params) -> float:
    comparison_magnitude = params.get('comparison_magnitude')
    if not comparison_magnitude:
        return 1.0
    return float(comparison_magnitude)



_REQUIRED_NON_EMPTY_PARAMS = {'target', 'benchmark', 'repository',
                              'start_git_hash', 'end_git_hash'}


def _validate_required_params(params) -> None:
    missing = _REQUIRED_NON_EMPTY_PARAMS - set(params.keys())
    if missing:
        raise InputValidationError(
                f'Missing required parameters: {list(missing)}')
    # Check that they're not empty.
    empty_keys = [key for key in _REQUIRED_NON_EMPTY_PARAMS if not params[key]]
    if empty_keys:
        raise InputValidationError(
                f'Parameters must not be empty: {empty_keys}')


EXPERIMENTAL_TELEMETRY_BENCHMARKS = {
    'performance_test_suite', 'performance_webview_test_suite',
    'telemetry_perf_tests', 'telemetry_perf_webview_tests'
}
EXPERIMENTAL_VR_BENCHMARKS = {'vr_perf_tests'}
EXPERIMENTAL_TARGET_SUPPORT = (
    EXPERIMENTAL_TELEMETRY_BENCHMARKS | EXPERIMENTAL_VR_BENCHMARKS)
