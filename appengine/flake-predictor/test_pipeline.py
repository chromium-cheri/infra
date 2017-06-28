"""
    An example pipeline formatting chrome_infra
    test results which will be used to train the
    test TensorFlow model
"""

import apache_beam as beam

SKIP = 1
PASS = 2
FAIL = 3
CRASH = 4
TIMEOUT = 5

ACCEPTED_RESULTS = [PASS, SKIP, FAIL, TIMEOUT, CRASH]
ORDER = ["label", "master_name", "builder_name", "build_number",
        "step_name", "usec_since_epoch", "test_name", "test_result",
        "num_skip", "num_pass", "num_fail", "num_crash", "num_timeout",
        "with_patch"]

class CSVAccumulator(object):
  """ Accumulator for combining all of the dictionaries from
      BiqQuery request and converting to CSV format
  """

  def __init__(self):
    self.rows = []
    self.header = ''
    self.set_header()

  def set(self, row):
    self.rows.append(row)

  def set_header(self):
    head = ''
    for item in ORDER:
      head += item + ','
    self.header = head[:-1]

  def get_header(self):
    return self.header

  def get_rows(self):
    return self.rows

  def csv_format(self):
    csv = self.header + '\n'
    for row in self.rows:
      temp = ''
      for key in ORDER:
        temp += str(row[key]) + ','
      csv += temp[:-1] + '\n'
    return csv

class ConvertToCSV(beam.CombineFn):
  """ Transform for converting from dictionaries to CSV format """

  def create_accumulator(self):
    return CSVAccumulator()

  def add_input(self, accumulator, i):
    accumulator.set(i)
    return accumulator

  def merge_accumulators(self, accumulators):
    accumulator = accumulators[0]
    csv = accumulator.csv_format()
    return csv

  def extract_output(self, accumulator):
    return accumulator

class FilterTestResults(beam.DoFn):
  """ Transform for filtering data points with results we don't support """
  def process(self, element):
    result = element['test_result']
    if (all(value in ACCEPTED_RESULTS for value in result) == True):
      yield element

class ConvertToString(beam.DoFn):
  """ Transform for converting test Results to their string equivalents
      for readability purposes
  """
  def process(self, element):
    result = element['test_result']
    for i in range(len(result)):
      if result[i] == SKIP:
        result[i] = 'SKIP'
      elif result[i] == PASS:
        result[i] = 'PASS'
      elif result[i] == FAIL:
        result[i] = 'FAIL'
      elif result[i] == CRASH:
        result[i] = 'CRASH'
      else:
        result[i] = 'TIMEOUT'
    yield element

class ConvertResultArrayToString(beam.DoFn):
  """ Transform to convert test_result array to string which will
      be easy to pipe into TensorFlow
  """
  def process(self, element):
    result_string = ''
    for result in element['test_result']:
      result_string += str(result) + ' '
    element['test_result'] = result_string[:-1]
    yield element

class AddResultNumFields(beam.DoFn):
  """ Transform for adding fields for the counts of each failure type
      for this run of that particular test
  """
  def process(self, element):
    result = element['test_result']
    element["num_skip"] = result.count(SKIP)
    element["num_pass"] = result.count(PASS)
    element["num_fail"] = result.count(FAIL)
    element["num_crash"] = result.count(CRASH)
    element["num_timeout"] = result.count(TIMEOUT)
    yield element

class AddWithPatchField(beam.DoFn):
  """ Transform for adding a field saying whether or not the test was
      performed on a patch
  """
  def process(self, element):
    if '(with patch)' in element['step_name']:
      element['with_patch'] = 'yes'
    else:
      element['with_patch'] = 'no'

    yield element

class AddLabelFailFlake(beam.DoFn):
  """ Transform for adding a label to every element used
      for creating a training dataset
  """
  def process(self, element):
    result = element['test_result']
    # Has a PASS or a SKIP means flaky, where 1 is flaky and 0 is not
    if (PASS in result or SKIP in result):
      element["label"] = 1
    else:
      element["label"] = 0

    yield element

def main():

  # Initial query takes only results that have failures in them
  # with the assumption that if PASS or SKIP is the first result,
  # then the entire test passed
  query = """
  SELECT
    master_name,
    builder_name,
    build_number,
    step_name,
    usec_since_epoch,
    t.test_name,
    t.actual as test_result
  FROM
    plx.google.chrome_infra.test_results.last7days,
    UNNEST(tests) AS t
  WHERE
    /* Looking for results that are not passing results
       as well as only looking a tests that were expected
       to pass
    */
    (t.actual[OFFSET(0)] = 3 /*FAIL*/
    OR t.actual[OFFSET(0)] = 4 /*CRASH*/
    OR t.actual[OFFSET(0)] = 5 /*TIMEOUT*/)
    AND (t.expected[OFFSET(0)] = 2 /* PASS */)
    AND (step_name = "browser_tests"
    OR step_name = "browser_tests (with patch)")
  LIMIT
    1000;
"""

  # Create the training pipeline
  p = beam.Pipeline(argv=['--project', 'flake-predictor'])

  _ = (p
       # Read data from BigQuery, read as dictionaries
       | beam.io.Read(beam.io.BigQuerySource(query=query,
                                             flatten_results=False,
                                             use_standard_sql=True))
       | beam.ParDo(FilterTestResults())
       | beam.ParDo(AddWithPatchField())
       | beam.ParDo(AddResultNumFields())
       | beam.ParDo(AddLabelFailFlake())
       | beam.ParDo(ConvertResultArrayToString())
       | beam.CombineGlobally(ConvertToCSV())
       # For now data is written locally
       | beam.io.WriteToText('o.txt'))
  p.run()

if __name__ == '__main__':
  main()
