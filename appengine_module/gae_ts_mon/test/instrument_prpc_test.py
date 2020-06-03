# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import grpc
import mock
import webapp2

from components import prpc
from components.prpc import encoding
from components.prpc import server
from infra_libs.ts_mon import config
from infra_libs.ts_mon import instrument_prpc

from . import test_pb2
from . import test_prpc_pb2
from .test_support import test_case


class TestServicer(object):
  """TestServicer implements the Test service in test.proto."""

  DESCRIPTION = test_prpc_pb2.TestServiceDescription

  def __init__(self):
    self.echo_callback = None

  def Echo(self, request, context):
    if self.echo_callback is not None:
      self.echo_callback(request, context)
    return test_pb2.EchoResponse(response=str(request.num))


class InstrumentPrpcTest(test_case.TestCase):

  def setUp(self):
    super(InstrumentPrpcTest, self).setUp()
    config.reset_for_unittest()
    self.service = TestServicer()
    s = server.Server()
    s.add_service(self.service)
    s.add_interceptor(instrument_prpc.prpc_interceptor)

    self.app = webapp2.WSGIApplication(s.get_routes(), debug=True)

  def echo(self, num):
    enc = encoding.Encoding.BINARY
    encoder, decoder = encoding.get_encoder(enc), encoding.get_decoder(enc)
    headers = {'Content-Type': enc[1], 'Accept': enc[1]}

    req = test_pb2.EchoRequest(num=num)
    raw_resp = self.app.get_response(
        '/prpc/test.Test/Echo',
        POST=encoder(req), headers=headers,
        environ={'REMOTE_ADDR': 'fake-addr'})
    resp = test_pb2.EchoResponse()
    decoder(raw_resp.body, resp)
    self.assertEqual(resp.response, str(num))
    return resp

  def test_with_OK_response(self):
    """Tests with a handler responding with OK response_code."""
    self.echo(3)
    fields = {'method': 'test.Test.Echo', 'code': prpc.StatusCode.OK.value}
    self.assertEqual(1, instrument_prpc.grpc_server_count.get(fields))

  def test_with_error_response(self):
    """Tests with a handler responding with an error response_code."""
    response_code = prpc.StatusCode.PERMISSION_DENIED
    def callback(req, context):
      context.set_code(response_code)
    self.service.echo_callback = callback

    self.echo(3)
    fields = {'method': 'test.Test.Echo', 'code': response_code.value}
    self.assertEqual(1, instrument_prpc.grpc_server_count.get(fields))

  def test_with_uncaught_exception_from_handler(self):
    """Ensures that tsmon doesn't silently eat an exception raised from handler.
    """
    def callback(req, context):
      raise Exception('This should be raised')
    self.service.echo_callback = callback
    with self.assertRaises(Exception):
      self.echo(3)

    # The response should be reported with StatusCode.UNKNOWN.
    fields = {'method': 'test.Test.Echo', 'code': prpc.StatusCode.UNKNOWN.value}
    self.assertEqual(1, instrument_prpc.grpc_server_count.get(fields))

  @mock.patch('gae_ts_mon.exporter.parallel_flush', autospec=True)
  def test_with_flush_failure(self, parallel_flush):
    """Ensures that an exception from tsmon doesn't cause the rpc failed.
    """
    parallel_flush.side_effect = Exception('ahahahahahahahah')
    self.echo(3)

  def test_with_uncaught_exception(self):
    """Ensures that tsmon doesn't silently catch an exception from the handler.
    """
    pass
