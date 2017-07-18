import json
import unittest

from google.appengine.api import memcache
from google.appengine.ext import ndb
from google.appengine.ext import testbed

from common import snippets
from mock import patch
from third_party import cloudstorage

SAMPLE_FILE = """
{
  "all_tests":[
    "test"
  ],
  "per_iteration_data": [
    {
      "test":[
        {
          "output_snippet" : "[RUN] test: pass [1:2:3/4.5:WARN:m] : () [] ="
        }
      ]
    }
  ]
}
"""
BAD_SAMPLE_FILE = " { { ] { } bad json ] ] { }}} "
TEST_PATH = '/bucket/testfile'

class GetOutputSnippetTest(unittest.TestCase):

  def setUp(self):

    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.testbed.init_app_identity_stub()
    self.testbed.init_blobstore_stub()
    self.testbed.init_datastore_v3_stub()
    self.testbed.init_memcache_stub()
    self.testbed.init_urlfetch_stub()
    cloudstorage.set_default_retry_params(None)

    self.master_name = 'test_master'
    self.builder_name = 'test_builder'
    self.build_number = 1234
    self.step_name = 'test_step'
    self.test_name = 'test'
    self.sample_json = json.loads(SAMPLE_FILE)
    self.empty_sample_json = json.loads('{}')
    self.snippet = "[RUN] test: pass [1:2:3/4.5:WARN:m] : () [] ="
    self.clean_snippet = ["RUN", "test", "pass", "WARN", "m"]

  def tearDown(self):
    self.testbed.deactivate()

  def test_get_json_file(self):
    ''' Test that sample json and parses it successfully '''
    f = cloudstorage.open(TEST_PATH, 'w')
    f.write(SAMPLE_FILE)
    f.close()
    json_file = snippets.get_json_file(TEST_PATH)
    self.assertEqual(json_file, self.sample_json)

  def test_parse_bad_json(self):
    ''' Test that retrieves bad json and tries to parse it '''
    f = cloudstorage.open(TEST_PATH, 'w')
    f.write(BAD_SAMPLE_FILE)
    f.close()
    json_file = snippets.get_json_file(TEST_PATH)
    self.assertEqual(json_file, None)

  def test_get_json_file_does_not_exist(self):
    ''' Test trying to retrieve file that does not exist '''
    json_file = snippets.get_json_file(TEST_PATH)
    self.assertEqual(json_file, None)

  def test_get_raw_output(self):
    ''' Check that raw output snippet is properly retrieved from json '''
    snippet = snippets.get_raw_output_snippet(self.sample_json, self.test_name)
    self.assertEqual(snippet, self.snippet)

  def test_fail_get_raw_output_empty_json(self):
    ''' Check that none is returned given empty json '''
    snippet = snippets.get_raw_output_snippet(
        self.empty_sample_json, self.test_name)
    self.assertEqual(snippet, None)

  def test_fail_get_raw_output_test_not_in_json(self):
    ''' Check that none is returned given empty json '''
    snippet = snippets.get_raw_output_snippet(
        self.sample_json, 'test_not_there')
    self.assertEqual(snippet, None)

  def test_process_snippet(self):
    ''' Check that the processed snippet is processed as expected '''
    snippet = snippets.process_snippet(self.snippet)
    self.assertEqual(snippet, self.clean_snippet)

  @patch.object(snippets, 'get_json_file')
  def test_get_processed_output(self, mock_json_file):
    ''' Mock json file to check that processed snippet is properly retrieved '''
    mock_json_file.return_value = self.sample_json
    snippet = snippets.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, self.clean_snippet)

  @patch.object(snippets, 'get_json_file')
  def test_fail_get_processed_output(self, mock_json_file):
    ''' Check returns none when given empty json file '''
    mock_json_file.return_value = self.empty_sample_json
    snippet = snippets.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, None)

  def test_get_processed_output_file_not_found(self):
    ''' Check none return on failure to retrieve file '''
    snippet = snippets.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, None)

  @patch.object(snippets, 'get_json_file')
  def test_get_processed_output_batch(self, mock_json_file):
    ''' Mock json file to check that processed snippet is properly retrieved '''
    mock_json_file.return_value = self.sample_json
    cleaned_snippets = snippets.get_processed_output_snippet_batch(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, [self.test_name])
    self.assertEqual(
        cleaned_snippets.items(), {self.test_name : self.clean_snippet}.items())

  @patch.object(snippets, 'get_json_file')
  def test_get_processed_output_batch_no_items(self, mock_json_file):
    ''' Mock json file to check that processed snippet is properly retrieved '''
    mock_json_file.return_value = self.sample_json
    cleaned_snippets = snippets.get_processed_output_snippet_batch(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, ['test_not_there'])
    self.assertEqual(cleaned_snippets, {})
