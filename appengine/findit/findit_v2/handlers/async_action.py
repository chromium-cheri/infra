# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging

from gae_libs.handlers.base_handler import BaseHandler, Permission
from google.appengine.ext import ndb

from findit_v2.model.culprit_action import CulpritAction
from findit_v2.services.projects import GetProjectAPI


class AsyncAction(BaseHandler):
  """Performs a culprit action asynchronously."""
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandlePost(self):
    # Args are a json-encoded dict sent as the push task's payload.
    task_args = json.loads(self.request.body)
    try:
      project_api = GetProjectAPI(task_args['project'])
      if task_args['action'] == 'NotifyCulprit':
        return self._Notify(project_api, task_args)
      elif task_args['action'] == 'RequestReview':
        return self._RequestReview(project_api, task_args)
      elif task_args['action'] == 'CommitRevert':
        return self._CommitRevert(project_api, task_args)
      error_message = 'Unknown action %s' % task_args['action']
      logging.error(error_message)
      return {'data': error_message}

    except KeyError as ke:
      error_message = (
          'Push task is missing required argument: %s' % ke.message)
      logging.error(error_message)
      return {'data': error_message}

  def _Notify(self, project_api, task_args):
    success = project_api.NotifyCulprit(
        ndb.Key(urlsafe=task_args['culprit_key']).get(),
        task_args['message'],
        silent_notification=task_args['silent_notification'])
    if not success:
      logging.warning('Notification failed')
      return BaseHandler.CreateError('Notification failed', return_code=500)
    return {'data': 'Notification successful'}

  def _RequestReview(self, project_api, task_args):
    revert = project_api.CreateRevert(
        ndb.Key(urlsafe=task_args['culprit_key']).get(),
        task_args['revert_description'])
    if not revert:
      return BaseHandler.CreateError('Revert creation failed', return_code=500)
    logging.info('Requesting revert %s to be reviewed', revert['id'])
    success = project_api.RequestReview(revert,
                                        task_args['request_review_message'])
    if not success:
      logging.warning('Requesting revert review failed')
      return BaseHandler.CreateError(
          'Requesting revert review failed', return_code=500)
    self._Save(task_args, revert, False)
    return None

  def _CommitRevert(self, project_api, task_args):
    revert = project_api.CreateRevert(
        ndb.Key(urlsafe=task_args['culprit_key']).get(),
        task_args['revert_description'])
    if not revert:
      return BaseHandler.CreateError('Revert creation failed', return_code=500)
    logging.info('Submitting revert %s', revert['id'])
    success = project_api.CommitRevert(
        revert, task_args['request_confirmation_message'])
    if not success:
      logging.warning('Revert submission failed')
      return BaseHandler.CreateError(
          'Submitting revert failed', return_code=500)
    self._Save(task_args, revert, True)
    return None

  @ndb.transactional
  def _Save(self, task_args, revert, committed):
    culprit = ndb.Key(urlsafe=task_args['culprit_key']).get()
    action = CulpritAction.CreateKey(culprit).get()
    if not action.revert_change:
      action.revert_change = revert['id']
      action.revert_committed = committed
      action.put()
    else:
      logging.warning(
          'Possible duplicate revert for culrpit %s.'
          'We created %s, but datastore says %s already exists.', culprit,
          revert['id'], action.revert_change)
