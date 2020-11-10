# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import pytest
import uuid

from google.protobuf import empty_pb2

from chromeperf.engine import combinators
from chromeperf.engine import evaluator as evaluator_module
from chromeperf.engine import event as event_module
from chromeperf.pinpoint import find_culprit_task_payload_pb2
from chromeperf.pinpoint.models import task as task_module
from chromeperf.pinpoint.workflows import bisection

from . import test_utils  # pylint: disable=relative-beyond-top-level
from . import bisection_test_util  # pylint: disable=relative-beyond-top-level



@pytest.fixture
def gitiles_commit_info(mocker):
    mock = mocker.patch('chromeperf.services.gitiles_service.commit_info')
    def _commit_info_stub(repository_url, git_hash, override=False):
        del repository_url
        return {
            'author': {
                'email': 'author@chromium.org',
            },
            'commit': git_hash,
            'committer': {
                'time': 'Fri Jan 01 00:01:00 2018 +1000'
            },
            'message':
            ('Subject.\n\nCommit message.\n'
             f'Reviewed-on: https://foo.bar/+/baz\n'
             'Change-Id: badc0ffeedeadbeef\n'
             f'Cr-Commit-Position: refs/heads/master@{{#{git_hash}}}'),
            'parents': [],
        }

    mock.side_effect = _commit_info_stub
    return mock


@pytest.fixture
def gitiles_commit_range(mocker):
    mock = mocker.patch('chromeperf.services.gitiles_service.commit_range')
    def _commit_range_stub(repository_url, first_git_hash, last_git_hash):
        assert first_git_hash.startswith('commit_')
        assert last_git_hash.startswith('commit_')
        first_idx = int(first_git_hash[len('commit_'):])
        last_idx = int(last_git_hash[len('commit_'):])
        return [
            {
                'author': {
                    'email': 'author@chromium.org',
                },
                'commit': f'commit_{idx}',
                'committer': {
                    'time': 'Fri Jan 01 00:01:00 2018 +1000'
                },
                'message':
                ('Subject.\n\nCommit message.\n'
                 f'Reviewed-on: https://foo.bar/+/baz\n'
                 'Change-Id: badc0ffeedeadbeef\n'
                 f'Cr-Commit-Position: refs/heads/master@{{#commit_{idx}}}'),
                'parents': [f'commit_{idx-1}'],
            }
            for idx in reversed(range(first_idx + 1, last_idx + 1))]

    mock.side_effect = _commit_range_stub
    return mock



def test_convert_params_smoketest(datastore_client, gitiles_commit_info):
    options = bisection.convert_params(
        {
            'start_git_hash': 'commit_0',
            'end_git_hash': 'commit_5',
            'repository': 'chromium',
            'target': 'some target',
            'benchmark': 'some benchmark',
        },
        datastore_client)
    assert options.start_change.base_commit.git_hash == 'commit_0'
    assert options.start_change.base_commit.repository.name == 'chromium'


def test_create_graph_smoketest(datastore_client, gitiles_commit_info):
    job = test_utils.MockJob(datastore_client.key('Job', str(uuid.uuid4())))
    options = bisection.convert_params(
        {
            'start_git_hash': 'commit_0',
            'end_git_hash': 'commit_5',
            'repository': 'chromium',
            'target': 'some target',
            'benchmark': 'some benchmark',
        },
        datastore_client)
    options.test_options.attempts = 2

    graph = bisection.create_graph(options)
    assert set(
            [e.to for e in graph.edges if e.from_ == 'performance_bisection']
        ) == set(['read_value_chromium@commit_0_0',
                  'read_value_chromium@commit_0_1',
                  'read_value_chromium@commit_5_0',
                  'read_value_chromium@commit_5_1']), (
            "There are edges from performance_bisection to read_values for "
            "start and end commits")
    assert set([v.id for v in graph.vertices]) == set(
            ['performance_bisection',
             'find_isolate_chromium@commit_0',
             'find_isolate_chromium@commit_5',
             'run_test_chromium@commit_0_0',
             'run_test_chromium@commit_0_1',
             'read_value_chromium@commit_0_0',
             'read_value_chromium@commit_0_1',
             'run_test_chromium@commit_5_0',
             'run_test_chromium@commit_5_1',
             'read_value_chromium@commit_5_0',
             'read_value_chromium@commit_5_1',
             ]), "Includes subgraphs of find_isolate, run_test, and read_value."

    task_module.populate_task_graph(datastore_client, job, graph)
    # Doesn't explode.


@pytest.fixture
def simple_job(datastore_client, gitiles_commit_info):
    job = test_utils.MockJob(datastore_client.key('Job', str(uuid.uuid4())))
    options = bisection.convert_params(
        {
            'start_git_hash': 'commit_0',
            'end_git_hash': 'commit_5',
            'repository': 'chromium',
            'target': 'some target',
            'benchmark': 'some benchmark',
            'builder': 'Some builder',
            'target': 'telemetry_perf_tests',
            'bucket': 'luci.bucket',
        },
        datastore_client)

    task_module.populate_task_graph(
        datastore_client, job,
        bisection.create_graph(options)
        )
    return job


def test_evaluate_graph_initially_expands_commit_range(
        simple_job, datastore_client, gitiles_commit_range):
    assert evaluator_module.evaluate_graph(
        event_module.build_event(
            type='initiate',
            target_task=None,
            payload=empty_pb2.Empty(),
        ),
        bisection.Evaluator(datastore_client, simple_job),
        task_module.task_graph_loader(datastore_client, simple_job),
    ) == {}

    # The first phase runs PrepareCommitsAction (call gitiles to expand the
    # start and end commit into a complete range), so check that the full
    # range of changes to explore has been populated.
    find_culprit = evaluator_module.evaluate_graph(
        event_module.build_event(
            type='select',
            target_task=None,
            payload=empty_pb2.Empty(),
        ),
        combinators.Selector(task_type='find_culprit'),
        task_module.task_graph_loader(datastore_client, simple_job),
    )
    assert len(find_culprit) == 1
    task_payload = find_culprit_task_payload_pb2.FindCulpritTaskPayload()
    list(find_culprit.values())[0].payload.Unpack(task_payload)
    assert len(task_payload.state.changes) == 6
    assert [ch.commits[0].git_hash for ch in task_payload.state.changes] == [
            'commit_0', 'commit_1', 'commit_2', 'commit_3', 'commit_4', 'commit_5']



## def test_evaluate_graph_todo(simple_job, datastore_client,
##                                       gitiles_commit_range):
##     evaluator = bisection.Evaluator(datastore_client, simple_job)
##     # Trigger first phase (prepare commits)
##     assert evaluator_module.evaluate_graph(
##         event_module.build_event(
##             type='initiate',
##             target_task=None,
##             payload=empty_pb2.Empty(),
##         ),
##         evaluator,
##         task_module.task_graph_loader(datastore_client, simple_job),
##     ) == {}
## 
##     # Second phase is...
##     assert evaluator_module.evaluate_graph(
##         event_module.build_event(
##             type='initiate',
##             target_task=None,
##             payload=empty_pb2.Empty(),
##         ),
##         evaluator,
##         task_module.task_graph_loader(datastore_client, simple_job),
##     ) == {'todo': 'todo'}



