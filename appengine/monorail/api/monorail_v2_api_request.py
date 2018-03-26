# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Classes to hold information parsed from a v2 API request.

To simplify our API handlers and avoid duplication of code, we parse some
info out of the request as soon as we get it and then pass a V2APIRequest
object to the handler methods.
"""

import logging

import webapp2

import settings
from businesslogic import work_env
from features import features_constants
from framework import authdata
from framework import exceptions
from framework import framework_bizobj
from framework import framework_constants
from framework import framework_views
from framework import monorailrequest
from framework import permissions
from framework import profiler
from framework import sql
from framework import template_helpers
from services import user_svc
from tracker import tracker_bizobj
from tracker import tracker_constants


class MonorailV2APIRequest(monorailrequest.MonorailRequestBase):
  """A class to hold information parsed from the v2 API request proto."""

  def __init__(self, cnxn, request, services, auth=None):
    """Parse tons of useful info from the given request object.

    Args:
      request: v2 API Request proto.
      services: connections to backend servers including DB.
      auth: fake auth object used during testing.
    """
    super(MonorailV2APIRequest, self).__init__(cnxn=cnxn)
    self.auth = auth or self._LookupLoggedInUser(services)

    self.me_user_id = self.auth.user_id
    self.viewed_username = None
    self.viewed_user_auth = None
    self.issue = None
    self.granted_perms = set()

    # query parameters
    self.params = {
      'can': 1,
      'start': 0,
      'num': 100,
      'q': '',
      'sort': '',
      'groupby': '',
      'projects': [],
      'hotlists':[]}
    self.use_cached_searches = True
    self.mode = None

    if hasattr(request, 'project_name'):
      self.project_name = request.project_name
      with work_env.WorkEnv(self, services) as we:
        self.project = we.GetProjectByName(self.project_name)
        self.params['projects'].append(self.project_name)
        if services.config:
          self.config = we.GetProjectConfig(self.project_id)
        if hasattr(request, 'local_id'):
          self.issue = we.GetIssueByLocalID(
              self.project_id, request.local_id, use_cache=False)
          self.granted_perms = tracker_bizobj.GetGrantedPerms(
              self.issue, self.auth.effective_ids, self.config)
    # TODO(jrobbins): lookup viewed user.
    # TODO(jrobbins): lookup viewed usergroup.
    self.LookupLoggedInUserPerms()

    # Build q.
    if hasattr(request, 'q') and request.q:
      self.params['q'] = request.q
    # TODO(jrobbins): parse can=
    if hasattr(request, 'start') and request.start:
      self.params['start'] = request.start
    if hasattr(request, 'num') and request.num:
      self.params['num'] = request.num
    if hasattr(request, 'sort') and request.sort:
      self.params['sort'] = request.sort

    self.query_project_names = self.GetParam('projects')
    self.group_by_spec = self.GetParam('groupby')
    self.sort_spec = self.GetParam('sort')
    self.query = self.GetParam('q')
    self.can = self.GetParam('can')
    self.start = self.GetParam('start')
    self.num = self.GetParam('num')

  def GetParam(self, query_param_name, default_value=None,
               _antitamper_re=None):
    return self.params.get(query_param_name, default_value)

  def GetPositiveIntParam(self, query_param_name, default_value=None):
    """Returns 0 if the user-provided value is less than 0."""
    return max(self.GetParam(query_param_name, default_value=default_value),
               0)

  def _LookupLoggedInUser(self, services):
    """Get information about the signed-in user (if any) from the request."""
    with self.profiler.Phase('get user info, if any'):
      return authdata.AuthData.FromRequest(self.cnxn, services)
