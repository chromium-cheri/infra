# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import copy
import httplib
import json
import os
from mock import patch
from mock import Mock
from mock import mock_open
import subprocess
import sys
import unittest

import wsgiref
from wsgiref.simple_server import make_server

from pylib import local_server
from pylib.local_server import LocalScreenshotLoader
from pylib.ui_catalogue import ScreenshotLoader


TEST_DATA = [
  {
    u'filters': {
      u'Screenshot Name': u'screenshot1',
      u'f1': u'f1_a',
      u'f2': u'f2_a'
    },
    u'tags': [],
    u'metadata': {
      u'm1': u'm1_a'
    },
    u'image_link': u'https://junk',
    u'location': u'NotAFile'
  }]

class LocalScreenshotLoaderTest(unittest.TestCase):
  """Tests for LocalScreenshotLoader
  """

  def setUp(self):
    self.loader = LocalScreenshotLoader()

  @patch('subprocess.check_output', return_value=json.dumps(TEST_DATA))
  def test_good_gs_read(self, _):
    expected_data = copy.deepcopy(TEST_DATA)
    expected_data[0][u'location'] = u'https://storage.cloud.google.com/NotAFile'
    self.assertEqual(expected_data,
                     self.loader.get_data(
                         'https://storage.cloud.google.com/dummy'))

  @patch('subprocess.check_output',
         side_effect=subprocess.CalledProcessError(-1, '', ''))
  def test_bad_gs_read(self, dummy_check_output):
    self.assertRaises(ScreenshotLoader.ScreenshotLoaderException,
                      self.loader.get_data,
                      'https://storage.cloud.google.com/dummy')


  @patch('__builtin__.open', mock_open(read_data=json.dumps(TEST_DATA)))
  def test_good_file_data(self):
    expected_data = copy.deepcopy(TEST_DATA)
    expected_data[0][u'location'] = u'/dir/NotAFile'
    self.assertEqual(expected_data,
                     self.loader.get_data('file:///dir/TestFile'))

  @patch('__builtin__.open', side_effect=IOError())
  def test_bad_file_read(self, dummy_open):
    self.assertRaises(ScreenshotLoader.ScreenshotLoaderException,
                      self.loader.get_data, 'file:///dir/TestFile')


@patch('wsgiref.simple_server.make_server', return_value = Mock(
    spec=wsgiref.simple_server.WSGIServer))
@patch('thread.start_new_thread')
class LocalStartupTests(unittest.TestCase):
  """Tests for main() function of local server.
  """

  def test_location_only(self, start_thread_mock, make_server_mock):
    sys.argv=['Test', 'Dummy location']
    local_server.main()
    self.assertEqual(1, start_thread_mock.call_count)
    start_thread_call_args = start_thread_mock.call_args[0]
    self.assertEqual((8080, 'Dummy location'), start_thread_call_args[1])
    self.assertEqual(1, make_server_mock.call_count)
    server_host, server_port, app = make_server_mock.call_args[0]
    self.assertEqual(8080, server_port)
    self.assertEqual('localhost', server_host)
    screenshot_loader = app.config['screenshot_loader']
    self.assertIsInstance(screenshot_loader, LocalScreenshotLoader)

  def test_port(self, start_thread_mock, make_server_mock):
    sys.argv=['Test', 'Dummy location', '--port', '1234']
    local_server.main()
    start_thread_call_args = start_thread_mock.call_args[0]
    self.assertEqual(1234, start_thread_call_args[1][0])
    self.assertEqual(1234, make_server_mock.call_args[0][1])

  def test_dont_open_page(self, start_thread_mock, make_server_mock):
    sys.argv=['Test', 'Dummy location', '--no-page']
    local_server.main()
    self.assertEqual(0, start_thread_mock.call_count)
    self.assertEqual(1, make_server_mock.call_count)

  def test_allow_remote_access(self, start_thread_mock, make_server_mock):
    sys.argv=['Test', 'Dummy location', '--allow-remote-access']
    local_server.main()
    self.assertEqual(1, start_thread_mock.call_count)
    self.assertEqual('', make_server_mock.call_args[0][0])


@patch('__builtin__.open', mock_open(read_data=json.dumps(TEST_DATA)))
class StaticFileTests(unittest.TestCase):
  """Tests for the static file handler, part 1

  Test everything except the paths opened. Testing the paths needs a different
  patch of open().
  """

  def setUp(self):
    with patch('wsgiref.simple_server.make_server', return_value = Mock(
        spec=wsgiref.simple_server.WSGIServer)) as make_server_mock:
      sys.argv=['Test', 'Dummy location', '--no-page']
      local_server.main()
      self.app = make_server_mock.call_args[0][2]

  @patch('os.path.isfile', return_value=True)
  def test_good_html(self, dummy_isfile):
    response = self.app.get_response('/DummyFile.html')
    self.assertEqual(httplib.OK, response.status_code)
    self.assertEqual('text/html', response.content_type)
    self.assertEqual(json.dumps(TEST_DATA), response.body)

  @patch('os.path.isfile', return_value=True)
  def test_good_css(self, dummy_isfile):
    response = self.app.get_response('/DummyFile.css')
    self.assertEqual(httplib.OK, response.status_code)
    self.assertEqual('text/css', response.content_type)

  @patch('os.path.isfile', return_value=True)
  def test_good_js(self, dummy_isfile):
    response = self.app.get_response('/DummyFile.js')
    self.assertEqual(httplib.OK, response.status_code)
    self.assertEqual('application/javascript', response.content_type)

  @patch('os.path.isfile', return_value=False)
  def test_bad_file(self, dummy_isfile):
    response = self.app.get_response('/DummyFile.js')
    self.assertEqual(httplib.NOT_FOUND, response.status_code)

  def test_bad_path(self):
    response = self.app.get_response('/../DummyFile.html')
    self.assertEqual(httplib.NOT_FOUND, response.status_code)



@patch('__builtin__.open')
@patch('os.path.isfile', Mock(return_value=True))
class StaticFilePathTests(unittest.TestCase):
  """Test that the static file handler opens the correct paths.
  """

  def setUp(self):
    with patch('wsgiref.simple_server.make_server', return_value = Mock(
        spec=wsgiref.simple_server.WSGIServer)) as make_server_mock:
      sys.argv=['Test', 'Dummy location', '--no-page']
      local_server.main()
      self.app = make_server_mock.call_args[0][2]
      script_path = os.path.realpath(__file__)
      self.static_base = os.path.dirname(
          os.path.dirname(os.path.dirname(script_path)))

  def test_good_html_path(self,  dummy_open):
    self.app.get_response('/DummyFile.html')
    self.assertEqual(os.path.join(self.static_base, 'DummyFile.html'),
                     dummy_open.call_args[0][0])

  @patch('os.path.isdir', Mock(return_value=True))
  def test_index(self, dummy_open):
    self.app.get_response('/DummyDir')
    self.assertEqual(os.path.join(self.static_base, 'DummyDir', 'index.html'),
                     dummy_open.call_args[0][0])
