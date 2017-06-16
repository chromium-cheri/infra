import collections                                                                  
from datetime import datetime                                                       
from datetime import timedelta                                                      
import json                                                                         
import re                                                                           
import sys                                                                          
                                                                                    
numpy_path = '/b/chromium/infra/ENV/local/lib/python2.7/site-packages/'
if numpy_path not in sys.path:                                                      
  sys.path.append(numpy_path)                                                       
                                                                                    
import numpy                                                                        
                                                                                    
# During importing, sys.path will be setup appropriately.                           
import remote_api # pylint: disable=W                                               
                                                                                    
from gae_libs.http.http_client_appengine import HttpClientAppengine                 
from model import analysis_status                                                   
from model.wf_analysis import WfAnalysis                                            
from model.wf_try_job import WfTryJob                                               
from model.wf_try_job_data import WfTryJobData                                      
from waterfall import buildbot                                                      
from waterfall import build_util                                                    

with open('metrics.data', 'rb') as f:
  try_jobs = json.load(f)


def Format(s):
  h = s /3600
  s = s % 3600
  m = s / 60
  s = s % 60
  return '%02d:%02d:%02d' % (h, m, s)

for t, data in try_jobs.iteritems():
  print '------------------- %s -----------------' % t
  for k, v in data.iteritems():
    v.sort()
    print '%s, %s, %s, %s, %s, %s, %s, %s' % (k, len(v), Format(numpy.percentile(v, 50)), Format(numpy.percentile(v, 70)), Format(numpy.percentile(v, 90)), Format(min(v)), Format(int(sum(v)/len(v))), Format(max(v)))

