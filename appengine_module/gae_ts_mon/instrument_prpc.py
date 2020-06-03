# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import time

from components import prpc
from infra_libs.ts_mon import exporter
from infra_libs.ts_mon.common import metrics
from infra_libs.ts_mon.common import distribution


grpc_server_count = metrics.CounterMetric(
    'grpc/server/count',
    'Total number of RPCs.',
    [
      metrics.StringField('method'), # full name of the grpc method
      metrics.IntegerField('code'),  # grpc.Code of the result
    ])


grpc_server_duration = metrics.CumulativeDistributionMetric(
    'grpc/server/duration',
    'Distribution of server-side RPC duration (in milliseconds).',
    [
        metrics.StringField('method'), # full name of the grpc method
        metrics.IntegerField('code'),  # grpc.Code of the result
    ],
    distribution.GeometricBucketer(),
    metrics.MetricsDataUnits.MILLISECONDS)


def prpc_interceptor(request, context, call_details, continuation):
  """Instruments and reports the pRPC request into the gRPC metrics.

  Args:
    request: deserialized request message.
    context: an instance of prpc.ServicerContext.
    call_details: an instance of prpc.HandlerCallDetails.
    continuation: a callback that resumes the processing.
  """
  start_time = time.time()
  is_exc_from_handler = False
  response_code = None

  try:
    # TODO(crbug/723958): context.timeout
    with exporter.parallel_flush(start_time):
      try:
        return continuation(request, context, call_details)
      except:
        is_exc_from_handler = True
        raise

  except Exception as exc:
    if is_exc_from_handler:
      # A parent interceptor may handle this exception, but it's the best to
      # have gae_ts_mon.prpc_interceptor() as the first interceptor.
      response_code = prpc.StatusCode.UNKNOWN
      logging.error('Unhandled exception raised from the handler: %s', exc)
      raise
    response_code = prpc.StatusCode.INTERNAL
    logging.error('Could not flush metrics: %s' % exc)

  finally:
    if response_code is None:
      response_code = context.code

    elapsed_ms = int((time.time() - start_time) * 1000)
    fields = {'method': call_details.method, 'code': response_code.value}
    grpc_server_count.increment(fields=fields)
    grpc_server_duration.add(elapsed_ms, fields=fields)
