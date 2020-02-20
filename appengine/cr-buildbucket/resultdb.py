# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This module integrates buildbucket with resultdb."""

from google.appengine.ext import ndb

from go.chromium.org.luci.resultdb.proto.rpc.v1 import recorder_pb2
from go.chromium.org.luci.resultdb.proto.rpc.v1 import invocation_pb2

from components import net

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
  if new_invocation:
    logging.info('Created a resultdb invocation %r', new_invocation.name)

  @ndb.transactional
  def txn():
    bundle = model.BuildBundle.get(build_id, infra=True)
    if not bundle:  # pragma: no cover
      return False
    with bundle.infra.mutate() as infra:
      rdb = infra.swarming
      if rdb.invocation:
        logging.warning('build already has an invocation %r', rdb.invocation)
        return False
      rdb.invocation = new_invocation.name
    bundle.put()
    return True

  return bool(new_invocation) and txn()


def _create_invocation(build):
  """Creates an invocation in resultdb for |build|."""
  # TODO(robertocn): tags/deadline/bigquery_exports
  new_invocation = invocation_pb2.Invocation(),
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
  """Call an rpc on resultdb."""
  try:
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
  except net.Error:
    return None
  response_placeholder.ParseFromString(content)
  return response_placeholder
