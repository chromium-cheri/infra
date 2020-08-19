# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import itertools
import logging

from chromeperf.engine import evaluator
from chromeperf.pinpoint import read_value
from chromeperf.pinpoint import run_tests
from chromeperf.pinpoint.models import change as change_module
from chromeperf.pinpoint.models import commit as commit_module

AnalysisOptions = collections.namedtuple('AnalysisOptions', (
    'comparison_magnitude',
    'min_attempts',
    'max_attempts',
))

BuildOptionTemplate = collections.namedtuple('BuildOptionTemplate',
                                             ('builder', 'target', 'bucket'))

TestOptionTemplate = collections.namedtuple(
    'TestOptionTemplate', ('swarming_server', 'dimensions', 'extra_args'))

ReadOptionTemplate = collections.namedtuple(
    'ReadOptionTemplate',
    ('benchmark', 'histogram_options', 'graph_json_options', 'mode'))

TaskOptions = collections.namedtuple(
    'TaskOptions',
    ('build_option_template', 'test_option_template', 'read_option_template',
     'analysis_options', 'start_change', 'end_change', 'pinned_change'))


def _CreateRunTestTaskTemplate(test_option_template, change, arguments):
  # Because we're calling "legacy" functions that deal with dictionaries of
  # options, we reconstitute the ones we know of and re-create the 'arguments'
  # dictionary that would have been passed to Pinpoint.
  # TODO(dberris): Fix this up so that when we delete the quests, we end up with
  # a simpler extra argument generation mechanism.
  return TestOptionTemplate(test_option_template.swarming_server,
                            test_option_template.dimensions,
                            ComputeExtraArgs(arguments, change))._asdict()


def _CreateReadTaskOptions(build_option_template, test_option_template,
                           read_option_template, analysis_options, change,
                           arguments):
  return read_value.TaskOptions(
      test_options=run_tests.TaskOptions(
          build_options=find_isolate.TaskOptions(
              change=change, **build_option_template._asdict()),
          attempts=analysis_options.min_attempts,
          **_CreateRunTestTaskTemplate(test_option_template, change,
                                       arguments)),
      **read_option_template._asdict())


def CreateGraph(options, arguments=None):
  if not isinstance(options, TaskOptions):
    raise ValueError(
        'options must be an instance of performance_bisection.TaskOptions')

  start_change = options.start_change
  end_change = options.end_change
  if options.pinned_change:
    start_change.Update(options.pinned_change)
    end_change.Update(options.pinned_change)

  start_change_read_options = _CreateReadTaskOptions(
      options.build_option_template, options.test_option_template,
      options.read_option_template, options.analysis_options, start_change,
      arguments if arguments else {})
  end_change_read_options = _CreateReadTaskOptions(
      options.build_option_template, options.test_option_template,
      options.read_option_template, options.analysis_options, end_change,
      arguments if arguments else {})

  # Given the start_change and end_change, we create two subgraphs that we
  # depend on from the 'find_culprit' task. This means we'll need to create
  # independent test options and build options from the template provided by the
  # caller.
  start_subgraph = read_value.CreateGraph(start_change_read_options)
  end_subgraph = read_value.CreateGraph(end_change_read_options)

  # Then we add a dependency from the 'FindCulprit' task with the payload
  # describing the options set for the performance bisection.
  find_culprit_task = evaluator.TaskVertex(
      id='performance_bisection',
      vertex_type='find_culprit',
      payload={
          'start_change':
              options.start_change.AsDict(),
          'end_change':
              options.end_change.AsDict(),
          'pinned_change':
              options.pinned_change.AsDict() if options.pinned_change else None,
          # We still persist the templates, because we'll need that data in case
          # we are going to extend the graph with the same build/test templates
          # in subgraphs.
          'analysis_options':
              options.analysis_options._asdict(),
          'build_option_template':
              options.build_option_template._asdict(),
          'test_option_template':
              options.test_option_template._asdict(),
          'read_option_template': {
              'histogram_options':
                  options.read_option_template.histogram_options._asdict(),
              'graph_json_options':
                  options.read_option_template.graph_json_options._asdict(),
              'benchmark':
                  options.read_option_template.benchmark,
              'mode':
                  options.read_option_template.mode,
          },

          # Because this is a performance bisection, we'll hard-code the
          # comparison mode as 'performance'.
          'comparison_mode':
              'performance',
          'arguments':
              arguments if arguments else {},
      })
  return evaluator.TaskGraph(
      vertices=list(
          itertools.chain(start_subgraph.vertices, end_subgraph.vertices)) +
      [find_culprit_task],
      edges=list(itertools.chain(start_subgraph.edges, end_subgraph.edges)) + [
          evaluator.Dependency(from_=find_culprit_task.id, to=v.id)
          for v in itertools.chain(start_subgraph.vertices,
                                   end_subgraph.vertices)
          if v.vertex_type == 'read_value'
      ])


class PrepareCommits(collections.namedtuple('PrepareCommits', ('job', 'task'))):
  # Save memory and avoid unnecessarily adding more attributes to objects of
  # this type.
  __slots__ = ()

  def __call__(self, _):
    start_change = change_module.reconstitute_change(
        self.task.payload['start_change'])
    end_change = change_module.reconstitute_change(
        self.task.payload['end_change'])
    try:
      # We're storing this once, so that we don't need to always get this when
      # working with the individual commits. This reduces our reliance on
      # datastore operations throughout the course of handling the culprit
      # finding process.
      #
      # TODO(dberris): Expand the commits into the full table of dependencies?
      # Because every commit in the chromium repository is likely to be building
      # against different versions of the dependencies (v8, skia, etc.)
      # we'd need to expand the concept of a changelist (CL, or Change in the
      # Pinpoint codebase) so that we know which versions of the dependencies to
      # use in specific CLs. Once we have this, we might be able to operate
      # cleanly on just Change instances instead of just raw commits.
      #
      # TODO(dberris): Model the "merge-commit" like nature of auto-roll CLs by
      # allowing the preparation action to model the non-linearity of the
      # history. This means we'll need a concept of levels, where changes in a
      # single repository history (the main one) operates at a higher level
      # linearly, and if we're descending into rolls that we're exploring a
      # lower level in the linear history. This is similar to the following
      # diagram:
      #
      #   main -> m0 -> m1 -> m2 -> roll0 -> m3 -> ...
      #                              |
      #   dependency ..............  +-> d0 -> d1
      #
      # Ideally we'll already have this expanded before we go ahead and perform
      # a bisection, to amortise the cost of making requests to back-end
      # services for this kind of information in tight loops.
      commits = commit_module.Commit.CommitRange(start_change.base_commit,
                                                 end_change.base_commit)
      self.task.payload.update({
          'commits': [
              collections.OrderedDict(
                  [('repository', start_change.base_commit.repository),
                   ('git_hash', start_change.base_commit.git_hash)])
          ] + [
              collections.OrderedDict(
                  [('repository', start_change.base_commit.repository),
                   ('git_hash', commit['commit'])])
              for commit in reversed(commits)
          ]
      })
      evaluator.UpdateTask(
          self.job,
          self.task.id,
          new_state='ongoing',
          payload=self.task.payload)
    except gitiles_service.NotFoundError as e:
      # TODO(dberris): We need to be more resilient to intermittent failures
      # from the Gitiles service here.
      self.task.payload.update({
          'errors':
              self.task.payload.get('errors', []) + [{
                  'reason': 'GitilesFetchError',
                  'message': e.message
              }]
      })
      evaluator.UpdateTask(
          self.job, self.task.id, new_state='failed', payload=self.task.payload)

  def __str__(self):
    return f'PrepareCommits(job={self.job.job_id}, task={self.task.id})'


class RefineExplorationAction(
    collections.namedtuple('RefineExplorationAction',
                           ('job', 'task', 'change', 'new_size'))):
  __slots__ = ()

  def __str__(self):
    return ('RefineExplorationAction'
            f'(job={self.job.job_id},'
            f' task={self.task.id},'
            f' change={self.change.id_string},'
            f' +{self.new_size} attempts)')

  def __call__(self, accumulator):
    # Outline:
    #   - Given the job and task, extend the TaskGraph to add new tasks and
    #     dependencies, being careful to filter the IDs from what we already see
    #     in the accumulator to avoid graph amendment errors.
    #   - If we do encounter graph amendment errors, we should log those and not
    #     block progress because that can only happen if there's concurrent
    #     updates being performed with the same actions.
    build_option_template = BuildOptionTemplate(
        **self.task.payload.get('build_option_template'))
    test_option_template = TestOptionTemplate(
        **self.task.payload.get('test_option_template'))

    # The ReadOptionTemplate is special because it has nested structures, so
    # we'll have to reconstitute those accordingly.
    read_option_template_map = self.task.payload.get('read_option_template')
    read_option_template = ReadOptionTemplate(
        benchmark=self.task.payload.get('read_option_template').get(
            'benchmark'),
        histogram_options=read_value.HistogramOptions(
            **read_option_template_map.get('histogram_options')),
        graph_json_options=read_value.GraphJsonOptions(
            **read_option_template_map.get('graph_json_options')),
        mode=read_option_template_map.get('mode'))

    analysis_options_dict = self.task.payload.get('analysis_options')
    if self.new_size:
      analysis_options_dict['min_attempts'] = min(
          self.new_size, analysis_options_dict.get('max_attempts', 100))
    analysis_options = AnalysisOptions(**analysis_options_dict)

    new_subgraph = read_value.CreateGraph(
        _CreateReadTaskOptions(build_option_template, test_option_template,
                               read_option_template, analysis_options,
                               self.change,
                               self.task.payload.get('arguments', {})))
    try:
      # Add all of the new vertices we do not have in the graph yet.
      additional_vertices = [
          v for v in new_subgraph.vertices if v.id not in accumulator
      ]

      # All all of the new edges that aren't in the graph yet, and the
      # dependencies from the find_culprit task to the new read_value tasks if
      # there are any.
      additional_dependencies = [
          new_edge for new_edge in new_subgraph.edges
          if new_edge.from_ not in accumulator
      ] + [
          evaluator.Dependency(from_=self.task.id, to=v.id)
          for v in new_subgraph.vertices
          if v.id not in accumulator and v.vertex_type == 'read_value'
      ]

      logging.debug(
          'Extending the graph with %s new vertices and %s new edges.',
          len(additional_vertices), len(additional_dependencies))
      evaluator.ExtendTaskGraph(
          self.job,
          vertices=additional_vertices,
          dependencies=additional_dependencies)
    except evaluator.InvalidAmendment as e:
      logging.error('Failed to amend graph: %s', e)


class UpdateTaskPayloadAction(
    collections.namedtuple('UpdateTaskPayloadAction', ('job', 'task'))):
  __slots__ = ()

  def __str__(self):
    return ('UpdateTaskPayloadAction'
            f'(job={self.job.job_id}, task={self.task.id})')

  def __call__(self, _):
    evaluator.UpdateTask(self.job, self.task.id, payload=self.task.payload)


class CompleteExplorationAction(
    collections.namedtuple('CompleteExplorationAction',
                           ('job', 'task', 'state'))):
  __slots__ = ()

  def __str__(self):
    return ('CompleteExplorationAction'
            f'(job={self.job.job_id}, task={self.task.id}, state={self.state})')

  def __call__(self, accumulator):
    # TODO(dberris): Maybe consider cancelling outstanding actions? Here we'll
    # need a way of synthesising actions if we want to force the continuation of
    # a task graph's evaluation.
    evaluator.UpdateTask(
        self.job, self.task.id, new_state=self.state, payload=self.task.payload)