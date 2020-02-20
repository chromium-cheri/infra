# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This module integrates buildbucket with resultdb."""

from go.chromium.org.luci.resultdb.proto.rpc.v1 import recorder_pb2
from go.chromium.org.luci.resultdb.proto.rpc.v1 import invocation_pb2

from components import net


def create_invocation(build):
  """Creates an invocation in resultdb for |build|."""
  invocation = invocation_pb2.Invocation()
  invocation.state = invocation_pb2.Invocation.ACTIVE
  # TODO(robertocn): tags/deadline/bigquery_exports

  request = recorder_pb2.CreateInvocationRequest(
      invocation_id=_compose_invocation_id(build),
      invocation=invocation,
  )

  return _call_api(
      host=build.proto.infra.resultdb.hostname,
      service='luci.resultdb.rpc.v1.Recorder',
      rpc='CreateInvocation',
      request=request,
      response_placeholder=invocation,
  )


def _compose_invocation_id(build):
  """Compose an invocation id based on the build id."""
  return 'build:%d' % build.proto.id


def _call_api(host, service, rpc, request, response_placeholder):
  """Call an rpc on resultdb."""
  url = 'https://{host}/prpc/{service}/{rpc}'.format(
      host=host,
      service=service,
      rpc=rpc,
  )
  try:
    content = net.request(
        url=url,
        method='POST',
        # TODO(robertocn): auth.
        payload=request.SerializeToString(),
        headers={'Content-Type': 'application/prpc; encoding=binary'}
    )
  except net.Error:
    return None
  response_placeholder.ParseFromString(content)
  return response_placeholder
