# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""ts_mon JavaScript proxy handler."""

from infra_libs import ts_mon

from framework import authdata
from framework import sql
from framework import xsrf


class MonorailTSMonJSHandler(ts_mon.TSMonJSHandler):

  def __init__(self, request=None, response=None):
    super(MonorailTSMonJSHandler, self).__init__(request, response)

    # TODO(CL): Remove
    '''
    Test it out locally in the JS console on localhost:

    fetch('/_/ts_mon_js.do', {credentials:'include',method:'POST',body:JSON.stringify({token:CS_env.token,metrics:{'frontend/issue_update_latency': {value:1.23,fields:{client_id: '12345678'}}}})}).then((res) => res.text()).then(text => console.log(text));
    '''

    self.register_metrics([
      ts_mon.FloatMetric('frontend/issue_update_latency', (
          'Latency between Issue Update form submission and page load of '
          'the subsequent issue page.'
        ), field_spec=[ts_mon.StringField('client_id')])])

  def xsrf_is_valid(self, body):
    """This method expects the body dictionary to include two fields:
    `token` and `user_id`.
    """
    cnxn = sql.MonorailConnection()
    token = body.get('token')
    email = body.get('user_email')
    services = self.app.config.get('services')
    auth = authdata.AuthData.FromEmail(cnxn, email, services, autocreate=False)

    try:
      xsrf.ValidateToken(token, auth.user_id, xsrf.XHR_SERVLET_PATH)
      return True
    except xsrf.TokenIncorrect:
      return False
