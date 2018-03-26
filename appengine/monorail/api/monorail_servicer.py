# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd


import functools
import logging
import time

from google.protobuf import json_format
from components.prpc import server

import settings
from api import monorail_v2_api_request
from framework import exceptions
from framework import framework_bizobj
from framework import monorailrequest
from framework import permissions
from framework import ratelimiter
from framework import sql
from proto import project_pb2
from project import project_helpers
from services import config_svc  # TODO(jrobbins): move to exceptions
from services import user_svc  # TODO(jrobbins): move to exceptions
from services import usergroup_svc  # TODO(jrobbins): move to exceptions
from tracker import tracker_bizobj

from infra_libs import ts_mon


class MonorailServicer(object):
  """Abstract base class for API servicers.
  """

  def __init__(self, services, rate_limiter):
    self.services = services
    self.rate_limiter = rate_limiter


def ConvertPRPCStatusToHTTPStatus(context):
  """pRPC uses internal codes 0..16, but we want to report HTTP codes."""
  return server._PRPC_TO_HTTP_STATUS.get(context.code[0], 500)


def monorail_v2_api_method():
  """Wrap handler with base checks, rate limiting, etc."""
  def new_decorator(func):
    @functools.wraps(func)
    def wrapper(self, request, context, auth=None):
      """Wrap monorail v2 API request handler method.

      Args:
        request: API request proto.
        context: prpc context to hold status code.
        auth: During unit testing, pass in an AuthData.

      Returns:
        The response proto as defined in the service definition .proto file
        and created by the wrapped function.
      """
      start_time = time.time()
      response = None
      client_id = None  # TODO(jrobbins): consider using client ID.
      requester = None
      mr = None
      try:
        # TODO(jrobbins): Change read_only check to be an exception
        # raised in sql.py.
        if (settings.read_only and
            not func.__name__.startswith(('Get', 'List'))):
          raise permissions.PermissionException(
              'This request is not allowed in read-only mode')

        cnxn = sql.MonorailConnection()
        mr = monorail_v2_api_request.MonorailV2APIRequest(
          cnxn, request, self.services, auth=auth)
        requester = mr.auth.email
        logging.info('requester is %r', requester)
        logging.info('request proto is:\n%r\n', request)

        AssertBaseChecks(mr)
        if self.rate_limiter:
          self.rate_limiter.CheckStart(client_id, requester, start_time)
        # TODO(jrobbins): Increment and enforce action limits.
        response = func(self, mr, request)
        logging.info('response proto is:\n%r\n', response)

      except user_svc.NoSuchUserException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.NOT_FOUND)
        context.details = 'The user does not exist.'
      except exceptions.NoSuchProjectException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.NOT_FOUND)
        context.details = 'The project does not exist.'
      except exceptions.NoSuchIssueException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.NOT_FOUND)
        context.details = 'The issue does not exist.'
      except config_svc.NoSuchComponentException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.NOT_FOUND)
        context.details = 'The component does not exist.'
      except permissions.BannedUserException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.PERMISSION_DENIED)
        context.details = 'The requesting user has been banned.'
      except permissions.PermissionException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.PERMISSION_DENIED)
        context.details = 'Permission denied.'
      except usergroup_svc.GroupExistsException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.INVALID_ARGUMENT)
        context.details = 'The user group already exists.'
      except config_svc.InvalidComponentNameException as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.INVALID_ARGUMENT)
        context.details = 'That component name is invalid.'
      # TODO(jrobbins): Increment and enforce action limits.
      except ratelimiter.ApiRateLimitExceeded as e:
        logging.info(e.message)
        context.set_code(server.StatusCode.PERMISSION_DENIED)
        context.details = 'The requester has exceeded API quotas limit.'
      # TODO(jrobbins): implement responses needed for oauth.
      # UnauthorizedException or oauth.InvalidOAuthTokenError
      # Client will refresh token and retry.
      # context.set_code(server.StatusCode.UNAUTHENTICATED)
      except Exception as e:
        logging.exception(e)
        context.set_code(server.StatusCode.INTERNAL)
        context.details = 'Unexpected error in monorail v2 API.'
      finally:
        if mr:
          mr.CleanUp()
        now = time.time()
        elapsed_ms = int((now - start_time) * 1000)
        if self.rate_limiter and client_id and requester:
          self.rate_limiter.CheckEnd(client_id, requester, now, start_time)
        RecordMonitoringStats(elapsed_ms, func, request, response, context)

      return response

    return wrapper
  return new_decorator


def RecordMonitoringStats(elapsed_ms, func, request, response, context):
  """Record monitoring info about this request."""

  method_identifier = 'monorail.' + func.func_name
  fields = {
    # pRPC uses its own statuses, but we report HTTP status codes.
    'status': ConvertPRPCStatusToHTTPStatus(context),
    # Use the api name, not the request path, to prevent an
    # explosion in possible field values.
    'name': method_identifier,
    'is_robot': False,
    }

  ts_mon.common.http_metrics.server_durations.add(
      elapsed_ms, fields=fields)
  ts_mon.common.http_metrics.server_response_status.increment(
      fields=fields)
  ts_mon.common.http_metrics.server_request_bytes.add(
      len(json_format.MessageToJson(request)), fields=fields)
  response_size = 0
  if response:
    response_size = len(json_format.MessageToJson(response))
    ts_mon.common.http_metrics.server_response_bytes.add(
        response_size, fields=fields)


def AssertBaseChecks(mr):
  """Base checks for API users.

  Args:
    mr: MonorailV2APIRequest including AuthData for the requesting user.

  Returns:
    Nothing

  Raises:
    # TODO(jrobbins): oauth exceptions.
    user_svc.NoSuchUserException: If the requester does not exist in Monorail.
    NoSuchProjectException: If the project does not exist in Monorail.
    permissions.BannedUserException: If the requester is banned.
    permissions.PermissionException: If the requester does not have
        permisssion to view.
  """
  # TODO(jrobbins): open the API to more than just signed in project members.
  if not settings.dev_mode:
    if not mr.auth.user_id:
      logging.info('TODO: open API to anon users')
      raise user_svc.NoSuchUserException()
    if mr.project:
      if not framework_bizobj.UserIsInProject(
          mr.project, mr.auth.effective_ids):
        logging.info('TODO: open API to non-project-members')
        raise permissions.PermissionException()

  # This could raise user_svc.NoSuchUserException
  if permissions.IsBanned(mr.auth.user_pb, mr.auth.user_view):
    raise permissions.BannedUserException(
        'The user %s has been banned from using Monorail' %
        mr.auth.email)
  if mr.project:
    if mr.project.state != project_pb2.ProjectState.LIVE:
      raise permissions.PermissionException(
          'API may not access project %s because it is not live'
          % mr.project_name)
    if not permissions.UserCanViewProject(
        mr.auth.user_pb, mr.auth.effective_ids, mr.project):
      raise permissions.PermissionException(
          'The user %s has no permission for project %s' %
          (mr.auth.email, mr.project_name))
  if mr.issue:
    granted_perms = tracker_bizobj.GetGrantedPerms(
        mr.issue, mr.auth.effective_ids, mr.config)
    if not permissions.CanViewIssue(
        mr.auth.effective_ids, mr.perms, mr.project, mr.issue,
        granted_perms=granted_perms):
      raise permissions.PermissionException(
        'User is not allowed to view this issue %s:%d' %
        (mr.issue.project_name, mr.issue.local_id))
