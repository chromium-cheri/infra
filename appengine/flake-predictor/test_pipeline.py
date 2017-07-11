"""
    An example pipeline formatting chrome_infra
    test results which will be used to train the
    test TensorFlow model
"""
import apache_beam as beam

from aenum import Enum

ORDER = ["label", "master_name", "builder_name", "build_number",
         "step_name", "usec_since_epoch", "test_name", "test_result",
         "num_skip", "num_pass", "num_fail", "num_crash", "num_timeout",
         "with_patch"]

class AcceptedResults(Enum):
  """ Result types that are valid for the pipeline. """
  SKIP = 1
  PASS = 2
  FAIL = 3
  CRASH = 4
  TIMEOUT = 5

class ConvertToCSV(beam.CombineFn):
  """ Transform for converting from dictionaries to CSV format """

  def create_accumulator(self):
    return []

  def add_input(self, accumulator, i):
    accumulator.append(i)
    return accumulator

  def merge_accumulators(self, accumulators):
    # Turns list of rows into one string
    accumulator = accumulators[0]
    csv = ''
    for row in accumulator:
      temp = ''
      for key in ORDER:
        temp += str(row[key]) + ','
      csv += temp[:-1] + '\n'
    return csv

  def extract_output(self, accumulator):
    return accumulator

class GenerateLabels(beam.CombineFn):
  """
     Transform for generating labels from the data to be written
     out to a separate file
  """

  def create_accumulator(self):
    return []

  def add_input(self, accumulator, i):
    accumulator.append(i)
    return accumulator

  def merge_accumulators(self, accumulators):
    accumulator = accumulators[0]
    labels = ''
    for row in accumulator:
      result = row['test_result']
      if (AcceptedResults.PASS.value in result
          or AcceptedResults.SKIP.value in result):
        labels += '1\n'
      else:
        labels += '0\n'
    return labels

  def extract_output(self, accumulator):
    return accumulator

class FilterTestResults(beam.DoFn):
  """ Transform for filtering data points with results we don't support """
  def process(self, element):
    results = element['test_result']
    accepted = [r.value for r in AcceptedResults]
    if (all(value in accepted for value in results) == True):
      yield element

class ConvertToString(beam.DoFn):
  """ Transform for converting test Results to their string equivalents
      for readability purposes
  """
  def process(self, element):
    result = element['test_result']
    for i in range(len(result)):
      if result[i] == AcceptedResults.SKIP.value:
        result[i] = 'SKIP'
      elif result[i] == AcceptedResults.PASS.value:
        result[i] = 'PASS'
      elif result[i] == AcceptedResults.FAIL.value:
        result[i] = 'FAIL'
      elif result[i] == AcceptedResults.CRASH.value:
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
    element["num_skip"] = result.count(AcceptedResults.SKIP.value)
    element["num_pass"] = result.count(AcceptedResults.PASS.value)
    element["num_fail"] = result.count(AcceptedResults.FAIL.value)
    element["num_crash"] = result.count(AcceptedResults.CRASH.value)
    element["num_timeout"] = result.count(AcceptedResults.TIMEOUT.value)
    yield element

class AddWithPatchField(beam.DoFn):
  """ Transform for adding a field saying whether or not the test was
      performed on a patch
  """
  def process(self, element):
    if '(with patch)' in element['step_name']:
      element['with_patch'] = True
    else:
      element['with_patch'] = False

    yield element

class AddLabelFailFlake(beam.DoFn):
  """ Transform for adding a label to every element used
      for creating a training dataset

      This function will label the data which will be fed
      into TensorFlow
  """
  def process(self, element):
    result = element['test_result']
    # Has a PASS or a SKIP means flaky, where 1 is flaky and 0 is not
    if (AcceptedResults.PASS.value in result
        or AcceptedResults.SKIP.value in result):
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
    100;
"""

  # Create the training pipeline
  p = beam.Pipeline(argv=['--project', 'flake-predictor'])

  data = (p
       # Read data from BigQuery, read as dictionaries
          | beam.io.Read(beam.io.BigQuerySource(query=query,
                                                flatten_results=False,
                                                use_standard_sql=True))
          | beam.ParDo(FilterTestResults())
          | beam.ParDo(AddWithPatchField())
          | beam.ParDo(AddResultNumFields())
          | beam.ParDo(AddLabelFailFlake())
          | beam.ParDo(ConvertResultArrayToString())
  )

  _ = (p
       | beam.CombineGlobally(ConvertToCSV(data))
       | 'WriteData' >> beam.io.WriteToText('train_data.txt')
  )

  _ = (p
       | beam.CombineGlobally(GenerateLabels(data))
       | 'WriteLabels' >> beam.io.WriteToText('train_labels.txt')
  )

  p.run()

if __name__ == '__main__':
  main()
