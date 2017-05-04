import json

from gae_libs.handlers.base_handler import BaseHandler, Permission
from gae_libs.http.http_client_appengine import HttpClientAppengine
from waterfall import swarming_util

class SwarmingReport(BaseHandler):
  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    try_job_id = self.request.get('try_job_id', '8981014755227720448')
    return {'data':
            json.loads(
                swarming_util.GetStepLog(
                    try_job_id, 'report', HttpClientAppengine(), 'report'))}
