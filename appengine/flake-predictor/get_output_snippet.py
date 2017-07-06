import json
import re

from google.cloud import storage

BUCKET = "flake-predictor-data"

def get_raw_output_snippet(
    mastername, buildername, buildnumber, step_name, test_name):
  '''
     Function to retrieve the output snippet for a given test.
     If the test data is not in the flake-predictor bucket, return
     None. Otherwise, return the snippet.
  '''

  # Fetches the file from google cloud storage as a string
  # and converts it to json file
  file_path = "%s/%s/%s/%s.json" % (mastername, buildername,
                                    buildnumber, step_name)
  client = storage.Client()
  bucket = client.get_bucket(BUCKET)
  blob = bucket.blob(file_path)
  json_string = blob.download_as_string()
  json_file = json.loads(json_string)

  if (test_name not in json_file['all_tests']):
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
  # Remove some punctuation entierly
  snippet = snippet.replace('[', '').replace(']', '').replace('"', '') \
                   .replace('(', '').replace(')', '')
  # Replace some punctuation with spaces so that it will be split on
  snippet = snippet.replace(':', ' ').replace('=', ' ')

  return (snippet.split())

def get_processed_output_snippet(
    mastername, buildername, buildnumber, step_name, test_name):
  '''
     Helper function that returns an ouput snippet for a given test that
     has been processed into a list of words
  '''
  snippet = get_raw_output_snippet(
      mastername, buildername, buildnumber, step_name, test_name)
  if snippet != None:
    return process_snippet(snippet)
  return None
