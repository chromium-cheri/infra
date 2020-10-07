# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import dataclasses
import itertools
import json
import logging
import ntpath
import posixpath

from google.cloud import datastore
from google.protobuf import any_pb2
from google.protobuf import empty_pb2

from chromeperf.engine import combinators
from chromeperf.engine import evaluator
from chromeperf.engine import predicates
from chromeperf.engine import task_pb2
from chromeperf.pinpoint import errors
from chromeperf.pinpoint import change_pb2
from chromeperf.pinpoint import result_reader_payload_pb2
from chromeperf.pinpoint import test_runner_payload_pb2
from chromeperf.pinpoint.actions import updates
from chromeperf.pinpoint.evaluators import isolate_finder
from chromeperf.pinpoint.evaluators import test_runner
from chromeperf.pinpoint.evaluators.tracing import histograms as tracing_histograms
from chromeperf.pinpoint.evaluators.tracing import reserved_infos
from chromeperf.pinpoint.models import job as job_module
from chromeperf.pinpoint.models import task as task_module
from chromeperf.services import isolate


@dataclasses.dataclass
class HistogramOptions:
    grouping_label: str
    story: str
    statistic: str
    histogram_name: str


@dataclasses.dataclass
class GraphJsonOptions:
    chart: str
    trace: str


@dataclasses.dataclass
class TaskOptions:
    test_options: test_runner.TaskOptions
    benchmark: str
    histogram_options: HistogramOptions
    graph_json_options: GraphJsonOptions
    mode: str


@dataclasses.dataclass
class CompleteResultReaderAction:
    datastore_client: datastore.Client
    job: job_module.Job
    task: task_pb2.Task
    state: str

    def __str__(self):
        return 'CompleteResultReaderAction(job = %s, task = %s)' % (
            self.job.job_id, self.task.id)

    @updates.log_transition_failures
    def __call__(self, _):
        updates.update_task(
            self.datastore_client,
            self.job,
            self.task.id,
            new_state=self.state,
            payload=self.task.payload,
        )


@dataclasses.dataclass
class ResultReaderEvaluator(task_module.PayloadUnpackingMixin):
    datastore_client: datastore.Client
    job: job_module.Job

    def CompleteWithError(self, task, reason, message):
        result_reader_payload = self.unpack(
            result_reader_payload_pb2.ResultReaderPayload,
            task.payload,
        )
        result_reader_payload.errors.append(
            task_pb2.ErrorMessage(reason=reason, message=message))
        task.payload.Pack(result_reader_payload)
        return [
            CompleteResultReaderAction(
                datastore_client=self.datastore_client,
                job=self.job,
                task=task,
                state='failed',
            )
        ]

    def __call__(self, task, _, accumulator):
        # TODO(dberris): Validate!
        # Outline:
        #   - Retrieve the data given the options.
        #   - Parse the data from the result file.
        #   - Update the state and payload with an action.

        if task.state in {'completed', 'failed'}:
            return None
        dep = accumulator.get(
            task.dependencies[0],
            combinators.TaskContext(state='unknown',
                                    payload=empty_pb2.Empty()))
        test_runner_payload = self.unpack(
            test_runner_payload_pb2.TestRunnerPayload, dep.payload)
        isolate_server = test_runner_payload.output.task_output.isolate_server
        isolate_hash = test_runner_payload.output.task_output.isolate_hash
        if dep.state == 'failed':
            return self.CompleteWithError(
                task, 'DependencyFailed',
                'Task dependency "%s" ended in failed state.' %
                (task.dependencies[0], ))

        if dep.state in {'pending', 'ongoing'}:
            return None

        try:
            task_payload = self.unpack(
                result_reader_payload_pb2.ResultReaderPayload, task.payload)
            data = retrieve_output_json(isolate_server, isolate_hash,
                                        task_payload.input.results_filename)
            if task_payload.input.mode == 'histogram_sets':
                return self.HandleHistogramSets(task, task_payload, data)
            elif task_payload.input.mode == 'graph_json':
                return self.HandleGraphJson(task, data)
            else:
                return self.CompleteWithError(
                    task, 'UnsupportedMode',
                    ('Pinpoint only currently supports reading '
                     'HistogramSets and GraphJSON formatted files.'))
        except (errors.FatalError, errors.InformationalError,
                errors.RecoverableError) as e:
            return self.CompleteWithError(task, type(e).__name__, repr(e))

    def HandleHistogramSets(self, task, task_payload, histogram_dicts):
        histogram_options = task_payload.input.histogram_options
        grouping_label = histogram_options.grouping_label
        histogram_name = histogram_options.histogram_name
        story = histogram_options.story
        statistic = histogram_options.statistic

        histograms = tracing_histograms.HistogramSet()
        histograms.ImportDicts(histogram_dicts)
        histograms_by_path = create_histogram_by_test_path(histograms)
        histograms_by_path_optional_grouping_label = (
            create_histogram_by_test_path(histograms,
                                          ignore_grouping_label=True))
        trace_urls = _find_trace_urls(histograms)
        test_paths_to_match = set([
            tracing_histograms.compute_test_path_from_components(
                histogram_name,
                grouping_label=grouping_label,
                story_name=story),
            tracing_histograms.compute_test_path_from_components(
                histogram_name,
                grouping_label=grouping_label,
                story_name=story,
                needs_escape=False)
        ])
        logging.debug('Test paths to match: %s', test_paths_to_match)
        try:
            result_values = extract_values_from_histograms(
                test_paths_to_match, histograms_by_path, histogram_name,
                grouping_label, story, statistic)
        except errors.ResultReaderNotFound:
            result_values = extract_values_from_histograms(
                test_paths_to_match,
                histograms_by_path_optional_grouping_label, histogram_name,
                None, story, statistic)
        logging.debug('Results: %s', result_values)
        task_payload.tries += 1
        task_payload.output.result_values.extend(result_values)
        task_payload.output.trace_urls.extend(
            result_reader_payload_pb2.ResultReaderPayload.Output.TraceUrl(
                key='trace',
                value=url['name'],
                url=url['url'],
            ) for url in trace_urls or [])

        task.payload.Pack(task_payload)
        return [
            CompleteResultReaderAction(
                datastore_client=self.datastore_client,
                job=self.job,
                task=task,
                state='completed',
            )
        ]

    def HandleGraphJson(self, task, data):
        chart = task.payload.get('graph_json_options', {}).get('chart', '')
        trace = task.payload.get('graph_json_options', {}).get('trace', '')
        if not chart and not trace:
            task.payload.update({
                'result_values': [],
                'tries': task.payload.get('tries', 0) + 1
            })
            return [CompleteResultReaderAction(self.job, task, 'completed')]

        if chart not in data:
            raise errors.ResultReaderChartNotFound(chart)
        if trace not in data[chart]['traces']:
            raise errors.ResultReaderTraceNotFound(trace)
        task.payload.update({
            'result_values': [float(data[chart]['traces'][trace][0])],
            'tries':
            task.payload.get('tries', 0) + 1
        })
        return [CompleteResultReaderAction(self.job, task, 'completed')]


class Evaluator(combinators.FilteringEvaluator):
    def __init__(self, datastore_client, job):
        super(Evaluator, self).__init__(
            predicate=predicates.All(predicates.TaskTypeEq('read_value'),
                                     predicates.TaskStateIn({'pending'})),
            delegate=combinators.SequenceEvaluator(evaluators=(
                combinators.TaskPayloadLiftingEvaluator(),
                ResultReaderEvaluator(datastore_client, job),
            )))


def ResultSerializer(task, _, accumulator):
    results = accumulator.setdefault(task.id, {})
    results.update({
        'completed':
        task.status in {'completed', 'failed', 'cancelled'},
        'exception':
        ','.join(e.get('reason') for e in task.payload.get('errors', []))
        or None,
        'details': []
    })

    trace_urls = task.payload.get('trace_urls')
    if trace_urls:
        results['details'].extend(trace_urls)


class Serializer(combinators.FilteringEvaluator):
    def __init__(self):
        super(Serializer, self).__init__(predicate=predicates.All(
            predicates.TaskTypeEq('read_value'),
            predicates.TaskStateIn(
                {'ongoing', 'failed', 'completed', 'cancelled'}),
        ),
                                         delegate=ResultSerializer)


def create_graph(options: TaskOptions):
    subgraph = test_runner.create_graph(options.test_options)
    path = None
    if is_windows({'dimensions': options.test_options.dimensions}):
        path = ntpath.join(options.benchmark, 'perf_results.json')
    else:
        path = posixpath.join(options.benchmark, 'perf_results.json')

    # We create a 1:1 mapping between a result_reader task and a run_test task.
    def GenerateVertexAndDep(attempts):
        for attempt in range(attempts):
            change_id = isolate_finder.change_id(
                options.test_options.build_options.change)
            result_reader_id = 'read_value_%s_%s' % (change_id, attempt)
            run_test_id = test_runner.task_id(change_id, attempt)
            result_reader_payload = result_reader_payload_pb2.ResultReaderPayload(
                input=result_reader_payload_pb2.ResultReaderPayload.Input(
                    benchmark=options.benchmark,
                    mode=options.mode,
                    results_filename=path,
                    histogram_options=result_reader_payload_pb2.
                    ResultReaderPayload.Input.HistogramOptions(
                        **dataclasses.asdict(options.histogram_options)),
                    graph_json_options=result_reader_payload_pb2.
                    ResultReaderPayload.Input.GraphJsonOptions(
                        **dataclasses.asdict(options.graph_json_options)),
                    change=change_pb2.Change(
                        commits=[
                            change_pb2.Commit(
                                repository=c.repository.name,
                                git_hash=c.git_hash,
                            ) for c in
                            options.test_options.build_options.change.commits
                        ],
                        patch=(change_pb2.GerritPatch(
                            server=options.test_options.build_options.change.
                            patch.server,
                            change=options.test_options.build_options.change.
                            patch.change,
                            revision=options.test_options.build_options.change.
                            patch.revision) if
                               options.test_options.build_options.change.patch
                               else None),
                    ),
                ),
                index=attempt,
            )
            encoded_payload = any_pb2.Any()
            encoded_payload.Pack(result_reader_payload)

            yield evaluator.TaskVertex(
                id=result_reader_id,
                vertex_type='read_value',
                payload=encoded_payload,
            ), evaluator.Dependency(from_=result_reader_id, to=run_test_id)

    for vertex, edge in GenerateVertexAndDep(options.test_options.attempts):
        subgraph.vertices.append(vertex)
        subgraph.edges.append(edge)

    return subgraph


def retrieve_isolate_output(isolate_server, isolate_hash, filename):
    logging.debug(f'Retrieving output'
                  '({isolate_server}, {isolate_hash}, {filename})')

    retrieve_result = isolate.retrieve(isolate_server, isolate_hash)
    response = json.loads(retrieve_result)
    output_files = response.get('files', {})

    if filename not in output_files:
        if 'performance_browser_tests' not in filename:
            raise errors.ResultReaderNoFile(filename)

        # TODO(simonhatch): Remove this once crbug.com/947501 is resolved.
        filename = filename.replace('performance_browser_tests',
                                    'browser_tests')
        if filename not in output_files:
            raise errors.ResultReaderNoFile(filename)

    output_isolate_hash = output_files[filename]['h']
    logging.debug('Retrieving %s', output_isolate_hash)

    return isolate.retrieve(isolate_server, output_isolate_hash)


def retrieve_output_json(isolate_server, isolate_hash, filename):
    isolate_output = retrieve_isolate_output(
        isolate_server,
        isolate_hash,
        filename,
    )

    # TODO(dberris): Use incremental json parsing through a file interface, to
    # avoid having to load the whole string contents in memory. See
    # https://crbug.com/998517 for more context.
    return json.loads(isolate_output)


def create_histogram_by_test_path(histograms, ignore_grouping_label=False):
    histograms_by_path = collections.defaultdict(list)
    for h in histograms:
        histograms_by_path[tracing_histograms.compute_test_path(
            h, ignore_grouping_label)].append(h)
    return histograms_by_path


def is_windows(arguments):
    dimensions = arguments.get('dimensions', ())
    if isinstance(dimensions, str):
        dimensions = json.loads(dimensions)
    for dimension in dimensions:
        if dimension['key'] == 'os' and dimension['value'].startswith('Win'):
            return True
    return False


def _find_trace_urls(histograms):
    # Get and cache any trace URLs.
    unique_trace_urls = set()
    for hist in histograms:
        trace_urls = hist.diagnostics.get(reserved_infos.TRACE_URLS.name)
        if trace_urls:
            unique_trace_urls.update(trace_urls)

    sorted_urls = sorted(unique_trace_urls)

    return [{'name': t.split('/')[-1], 'url': t} for t in sorted_urls]


def extract_values_from_histograms(test_paths_to_match, histograms_by_path,
                                   histogram_name, grouping_label, story,
                                   statistic):
    result_values = []
    matching_histograms = list(
        itertools.chain.from_iterable(
            histograms_by_path.get(histogram)
            for histogram in test_paths_to_match
            if histogram in histograms_by_path))
    logging.debug('Histograms in results: %s', histograms_by_path.keys())
    if matching_histograms:
        logging.debug('Found %s matching histograms: %s',
                      len(matching_histograms),
                      [h.name for h in matching_histograms])
        for h in matching_histograms:
            result_values.extend(_get_values_or_statistic(statistic, h))
    elif histogram_name:
        # Histograms don't exist, which means this is summary
        summary_value = []
        for test_path, histograms_for_test_path in histograms_by_path.items():
            for test_path_to_match in test_paths_to_match:
                if test_path.startswith(test_path_to_match):
                    for h in histograms_for_test_path:
                        summary_value.extend(
                            _get_values_or_statistic(statistic, h))
                        matching_histograms.append(h)

        logging.debug('Found %s matching summary histograms',
                      len(matching_histograms))
        if summary_value:
            result_values.append(sum(summary_value))

        logging.debug('result values: %s', result_values)

    if not result_values and histogram_name:
        if matching_histograms:
            raise errors.ResultReaderNoValues()
        else:
            conditions = {'histogram': histogram_name}
            if grouping_label:
                conditions['grouping_label'] = grouping_label
            if story:
                conditions['story'] = story
            reason = ', '.join(list(':'.join(i) for i in conditions.items()))
            raise errors.ResultReaderNotFound(reason)
    return result_values


def _get_values_or_statistic(statistic, hist):
    if not statistic:
        return hist.sample_values

    if not hist.sample_values:
        return []

    if statistic == 'avg':
        return [hist.running.mean]
    elif statistic == 'min':
        return [hist.running.min]
    elif statistic == 'max':
        return [hist.running.max]
    elif statistic == 'sum':
        return [hist.running.sum]
    elif statistic == 'std':
        return [hist.running.stddev]
    elif statistic == 'count':
        return [hist.running.count]
    raise errors.ResultReaderUnknownStat(statistic)
