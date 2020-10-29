# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import dataclasses
import flask
import json

from google.cloud import datastore

import chromeperf.pinpoint.models.task as task_module
from chromeperf.pinpoint.evaluators import isolate_finder
from chromeperf.pinpoint.evaluators import result_reader
from chromeperf.pinpoint.evaluators import test_runner
from chromeperf.pinpoint import find_isolate_task_payload_pb2
from chromeperf.pinpoint import result_reader_payload_pb2
from chromeperf.pinpoint import test_runner_payload_pb2

_PAYLOAD_TYPE_MAP = {
    'find_isolate': find_isolate_task_payload_pb2.FindIsolateTaskPayload,
    'read_value': result_reader_payload_pb2.ResultReaderPayload,
    'run_test': test_runner_payload_pb2.TestRunnerPayload,
}

_TASK_MODULE_MAP = {
    'find_isolate': isolate_finder,
    'read_value': result_reader,
    'run_test': test_runner,
}


@dataclasses.dataclass
class _MockJob:
    key: datastore.Key
    user: str = dataclasses.field(default='test-user@example.com')
    url: str = dataclasses.field(default='https://pinpoint.service/job')
    comparison_mode: str = dataclasses.field(default='performance')

    @property
    def job_id(self):
        return str(self.key.id)


def _dataclass_from_dict(klass, d):
    try:
        fieldtypes = {f.name: f.type for f in dataclasses.fields(klass)}
        return klass(
            **{f: _dataclass_from_dict(fieldtypes[f], d[f])
               for f in d})
    except:
        return d


def _task_entity_to_dict(task_entity: datastore.entity.Entity):
    task_dict = dataclasses.asdict(task_module.Task.FromEntity(task_entity))
    try:
        if task_dict['task_type'] in _PAYLOAD_TYPE_MAP:
            payload = task_dict['payload']
            proto_type = _PAYLOAD_TYPE_MAP[task_dict['task_type']]
            result = proto_type()
            if not payload.Unpack(result):
                raise TypeError(
                    f'Mismatched payload type: '
                    f'(expecting: {proto_type.__name__}, '
                    f'got: {payload.type_url})', )
            task_dict['payload'] = result
    except Exception as e:
        task_dict['payload_decode_error'] = str(e)
    return task_dict


def CreateApp(client: datastore.Client = datastore.Client()):
    app = flask.Flask(__name__)

    @app.route("/debug/jobs/<job_id>", methods=['GET', 'POST'])
    def job(job_id):  # pylint: disable=unused-variable
        job_key = client.key('Job', job_id)

        if flask.request.method == 'GET':
            with client.transaction():
                entities = client.query(kind='Task', ancestor=job_key).fetch()
                tasks = [_task_entity_to_dict(t) for t in entities]
            return json.dumps(tasks)

        if flask.request.method == 'POST':
            req = flask.request.get_json()
            mod = _TASK_MODULE_MAP[req['type']]
            options = _dataclass_from_dict(mod.TaskOptions, req['options'])
            graph = mod.create_graph(options)

            # TODO(fancl): Use real job instead of mock
            task_module.populate_task_graph(client, _MockJob(job_key), graph)
            return

    @app.route("/debug/jobs/<job_id>/tasks/<task_id>")
    def task(job_id, task_id):  # pylint: disable=unused-variable
        job_key = client.key('Job', job_id)
        entity = client.get(client.key('Task', task_id, parent=job_key))
        return json.dumps(_task_entity_to_dict(entity))

    return app
