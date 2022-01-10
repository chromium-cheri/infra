import sys
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/lib/googlecloudsdk")
sys.path.insert(
    0, "/usr/local/google/home/pasthana/google-cloud-sdk/platform/google_appengine")

#remove stray google module from sys path
if 'google' in sys.modules:
  del sys.modules['google']

#confirm that local sdk is imported properly
try:
  import dev_appserver
  dev_appserver.fix_sys_path()
except ImportError:
  print('Please make sure the App Engine SDK is in your PYTHONPATH.')
  raise

from google.appengine.ext import ndb
from model.wf_config import FinditConfig
from model.code_coverage import PresubmitCoverageData
from google.appengine.ext.remote_api import remote_api_stub

remote_api_stub.ConfigureRemoteApiForOAuth('findit-for-me-staging.appspot.com',
                                           '/_ah/remote_api')

def CalculateAbsolutePercentages(coverage_data):
  """Calculates absolute coverage percentages for the given coverage data.

  Args:
    coverage_data (list): A list of File in coverage proto.

  Returns:
    A list of CoveragePercentage model entities.
  """
  results = []
  for per_file_data in coverage_data:
    print per_file_data['path']
    if per_file_data['path'] != '//chrome/browser/tab/java/src/org/chromium/chrome/browser/tab/state/CriticalPersistedTabData.java':
      continue
    covered_lines = 0
    total_lines = 0
    for range_data in per_file_data['lines']:
      num_lines = range_data['last'] - range_data['first'] + 1
      total_lines += num_lines
      covered_lines += num_lines if range_data['count'] > 0 else 0
      

    assert total_lines > 0, (
        'Valid coverage data is expected to have at least one executable file.')

    print (covered_lines*100.0)/total_lines

query = PresubmitCoverageData.query(
    PresubmitCoverageData.cl_patchset.change == 3323987,
    PresubmitCoverageData.cl_patchset.patchset == 2)

more = True
cursor = None
page_size = 500
total = 0
results, cursor, _ = query.fetch_page(
    page_size,
    start_cursor=cursor,
    config=ndb.ContextOptions(use_cache=False))
for x in results:
    for data in x.data:
        covered = 0
        total = 0
        if data['path'] == '//chrome/browser/tab/java/src/org/chromium/chrome/browser/tab/state/CriticalPersistedTabData.java':
          for line in data['lines']:
              
              for i in range(line['first'], line['last']+1): 
                total += 1
                if line['count']>0:
                  count = 1
                  covered += 1
                print "%d %d" % (count,i)
          print (covered*100.0)/total
    CalculateAbsolutePercentages(x.data)
