# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This module integrates buildbucket with resultdb."""

import logging

from google.appengine.ext import ndb

from components import net
from go.chromium.org.luci.resultdb.proto.rpc.v1 import recorder_pb2
from go.chromium.org.luci.resultdb.proto.rpc.v1 import invocation_pb2

import model


def sync(build):
  """Syncs the build with resultdb.

  Currently, only creates an invocation for the build if none exists yet.

  Returns a boolean indicating whether datastore changes were made.
  """
  rdb = build.proto.infra.resultdb

  if not rdb.hostname or rdb.invocation:
    return False

  new_invocation = _create_invocation(build)
  assert new_invocation

  @ndb.transactional
  def txn():
    infra_entity = model.BuildInfra.key_for(
        ndb.Key(model.Build, build.proto.id)
    ).get()
    assert infra_entity
    with infra_entity.mutate() as infra:
      rdb = infra.resultdb
      if rdb.invocation:
        logging.warning('build already has an invocation %r', rdb.invocation)
        return False
      rdb.invocation = new_invocation.name
    infra_entity.put()
    return True

  return txn()


def _create_invocation(build):
  """Creates an invocation in resultdb for |build|."""
  # TODO(robertocn): tags/deadline/bigquery_exports
  # TODO(robertocn): Create an invocation like
  #     "build:<project>/<bucket>/<builder>/<number>" if number is available,
  #     and make it include the "build:<id>" inv.
  new_invocation = invocation_pb2.Invocation()
  invocation_id = 'build:%d' % build.proto.id
  request = recorder_pb2.CreateInvocationRequest(
      invocation_id=invocation_id,
      invocation=new_invocation,
      request_id=invocation_id,
  )

  return _call_api(
      host=build.proto.infra.resultdb.hostname,
      service='luci.resultdb.rpc.v1.Recorder',
      rpc='CreateInvocation',
      request=request,
      response_placeholder=new_invocation,
  )


def _call_api(host, service, rpc, request, response_placeholder):
  """Makes an rpc to resultdb."""
  content = net.request(
      url='https://{host}/prpc/{service}/{rpc}'.format(
          host=host,
          service=service,
          rpc=rpc,
      ),
      method='POST',
      scopes=net.EMAIL_SCOPE,
      payload=request.SerializeToString(),
  )
  response_placeholder.ParseFromString(content)
  return response_placeholder
