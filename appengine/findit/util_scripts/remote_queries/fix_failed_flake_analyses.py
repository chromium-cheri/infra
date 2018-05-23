import os
import sys

# Append paths so that dependencies would work.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

# Activate script as findit prod.
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

# Add imports below.
import datetime
import textwrap

from google.appengine.ext import db

from gae_libs.pipelines import pipeline
from libs import analysis_status
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from pipelines.flake_failure.analyze_flake_pipeline import AnalyzeFlakePipeline


def _IterateOverIncompleteAnalyses(start_date, end_date, PAGE_SIZE=500):
  cursor = None
  more = True
  while more:
    query = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time >= start_date,
        MasterFlakeAnalysis.request_time < end_date)
    analyses, cursor, more = query.fetch_page(PAGE_SIZE, start_cursor=cursor)
    for analysis in analyses:
      if not analysis.completed:
        yield analysis


def SetIncompleteAnalysesToError(start_date, end_date, page_size):
  error = {
    'title': 'unknown',
    'description': 'unknown',
    'message': 'unknown',
  }
  count = 0
  for analysis in _IterateOverIncompleteAnalyses(start_date, end_date, page_size):
    count += 1
    print count, ':', 'https://findit-for-me.appspot.com/waterfall/flake?key=%s' % analysis.key.urlsafe()
    if not analysis.root_pipeline_id:
      analysis.Update(
        status=analysis_status.ERROR,
        error=error,
        start_time=(analysis.start_time or analysis.request_time) + datetime.timedelta(0, 1, 0),
        end_time=(analysis.updated_time or analysis.start_time or analysis.request_time) + datetime.timedelta(0, 2, 0)
      )
    else:
      pipeline_key = db.Key.from_path('_AE_Pipeline_Record', analysis.root_pipeline_id)
      pr = db.get(pipeline_key)
      analysis.Update(
        status=analysis_status.ERROR,
        error=error,
        start_time=analysis.start_time or pr.start_time,
        end_time=analysis.end_time or pr.finalized_time or (pr.start_time + datetime.timedelta(0, 1, 0)),
      )

 
def DeleteSpammingAnalysis(start_date, end_date, page_size):
  cursor = None
  more = True
  count = 0
  while more:
    query = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.builder_name == 'Win10 Tests x64 (dbg)',
        MasterFlakeAnalysis.request_time >= start_date,
        MasterFlakeAnalysis.request_time < end_date)
    analyses, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    for analysis in analyses:
      if not analysis.data_points and not analysis.root_pipeline_id:
        count += 1
        print count, ':', 'https://findit-for-me.appspot.com/waterfall/flake?key=%s' % analysis.key.urlsafe()


if __name__ == '__main__':
  start_date = datetime.datetime(2018, 5, 12)
  end_date = datetime.datetime(2018, 5, 23)
  page_size = 500

  #SetIncompleteAnalysesToError(start_date, end_date, page_size)
  DeleteSpammingAnalysis(start_date, end_date, page_size)
