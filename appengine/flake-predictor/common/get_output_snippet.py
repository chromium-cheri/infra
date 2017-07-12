import json
import re

from google.cloud import exceptions
from google.cloud import storage

BUCKET = "flake-predictor-data"

def get_json_file(file_path):
  '''
     Function to download the json file. Returns None if the
     json file could not be downloaded
  '''

  client = storage.Client()
  bucket = client.get_bucket(BUCKET)
  blob = bucket.blob(file_path)

  try:
    json_string = blob.download_as_string()
  except exceptions.NotFound:
    print 'Error: file on path %s not found ' % file_path
    return None

  json_file = json.loads(json_string)
  return json_file

def get_raw_output_snippet(json_file, test_name):
  '''
     Function to retrieve the output snippet from a json file.
     If the test data is not in the flake-predictor bucket, return
     None. Otherwise, return the snippet.
  '''
  # If the json file doesn't have the correct fields, or if the
  # test is not in the json file, return None
  if (json_file.get('all_tests') == None):
    return None
  if test_name not in json_file['all_tests']:
    return None

  else:
    test_data = json_file["per_iteration_data"][0][test_name]
    snippet = test_data[0]['output_snippet']
  return snippet

def process_snippet(snippet):
  '''
     Function for taking a snippet as a large string and processing it into
     a list of separate words. Certain punctuation is replaced
  '''
  # Remove the pointers/noisy numbers
  snippet = re.sub(r"\[\d+\:\d+\:\d+\/\d+\.\d+",'', snippet)
  # Remove periods at the end of sentences
  snippet = re.sub(r"\.(\s)", ' ', snippet)
  # Remove some punctuation entirely
  snippet = snippet.replace('[', '').replace(']', '').replace('"', '')
  snippet = snippet.replace('(', '').replace(')', '')
  # Replace some punctuation with spaces so that it will be split on
  snippet = snippet.replace(':', ' ').replace('=', ' ')

  return (snippet.split())

def get_processed_output_snippet(
    master_name, builder_name, build_number, step_name, test_name):
  '''
     Function that returns an ouput snippet for a given test that
     has been processed into a list of words
  '''
  file_path = "%s/%s/%s/%s.json" % (master_name, builder_name,
                                    build_number, step_name)
  json_file = get_json_file(file_path)

  if json_file == None:
    return None
  else:
    snippet = get_raw_output_snippet(json_file, test_name)
    if snippet != None:
      return process_snippet(snippet)
    return None
