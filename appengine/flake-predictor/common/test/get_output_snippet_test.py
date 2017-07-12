import json
import unittest
import os
import sys
import urllib2

from mock import patch

_PARENT = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _PARENT)

import get_output_snippet

class getOutputSnippetTest(unittest.TestCase):

  def setUp(self):

    self.master_name = 'test_master'
    self.builder_name = 'test_builder'
    self.build_number = 1234
    self.step_name = 'test_step'
    self.test_name = 'test'
    self.sample_file = """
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
    self.sample_json = json.loads(self.sample_file)
    self.empty_sample_json = json.loads('{}')
    self.snippet = "[RUN] test: pass [1:2:3/4.5:WARN:m] : () [] ="
    self.clean_snippet = ["RUN", "test", "pass", "WARN", "m"]

  # Test for get_json_file
  def testGetNonExistantFile(self):
    ''' Test trying to retrieve file that does not exist '''
    file_path = "%s/%s/%s/%s.json" % (self.master_name, self.builder_name,
                                      self.build_number, self.step_name)
    snippet = get_output_snippet.get_json_file(file_path)
    self.assertEqual(snippet, None)

  # Test for get_raw_output_snippet
  def testGetRawOutput(self):
    ''' Check that raw output snippet is properly retrieved from json '''
    snippet = get_output_snippet.get_raw_output_snippet(
        self.sample_json, self.test_name)
    self.assertEqual(snippet, self.snippet)

  def testFailGetRawOutput(self):
    ''' Check that none is returned given empty json '''
    snippet = get_output_snippet.get_raw_output_snippet(
        self.empty_sample_json, self.test_name)
    self.assertEqual(snippet, None)

  # Test for process_snippet
  def testProcessSnippet(self):
    ''' Check that the processed snippet is processed as expected '''
    snippet = get_output_snippet.process_snippet(self.snippet)
    self.assertEqual(snippet, self.clean_snippet)

  # Tests for get_processed_output_snippet
  @patch.object(get_output_snippet, 'get_json_file')
  def testGetProcessedOutput(self, mock_json_file):
    ''' Mock json file to check that processed snippet is properly retrieved '''
    mock_json_file.return_value = self.sample_json
    snippet = get_output_snippet.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, self.clean_snippet)

  @patch.object(get_output_snippet, 'get_json_file')
  def testGetBadProcessedOutput(self, mock_json_file):
    ''' Check returns none when given empty json file '''
    mock_json_file.return_value = self.empty_sample_json
    snippet = get_output_snippet.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, None)

  def testGetProccessedOutputFileNotFound(self):
    ''' Check none return on failure to retrieve file '''
    snippet = get_output_snippet.get_processed_output_snippet(
        self.master_name, self.builder_name, self.build_number,
        self.step_name, self.test_name)
    self.assertEqual(snippet, None)

def main():
  unittest.main()

if __name__ == '__main__':
  main()
