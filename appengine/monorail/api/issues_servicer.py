# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from api import monorail_servicer
from api.api_proto import issues_pb2
from api.api_proto import issues_prpc_pb2


class IssuesServicer(monorail_servicer.MonorailServicer):
  """Handle API requests related to Issue objects.
  """

  DESCRIPTION = issues_prpc_pb2.IssuesServiceDescription

  @monorail_servicer.monorail_v2_api_method()
  def CreateIssue(self, mr, request):
    return self.DoCreateIssue(mr, request)

  def DoCreateIssue(self, _mr, request):
    assert isinstance(request, issues_pb2.CreateIssueRequest)
    assert request.project_name
    assert request.issue
    response = issues_pb2.Issue()
    response.CopyFrom(request.issue)
    return response

  @monorail_servicer.monorail_v2_api_method()
  def DeleteIssueComment(self, mr, request):
    return self.DoDeleteIssueComment(mr, request)

  def DoDeleteIssueComment(self, _mr, request):
    assert isinstance(request, issues_pb2.DeleteIssueCommentRequest)
    assert request.project_name
    assert request.local_id
    assert request.comment_id
    response = issues_pb2.Comment(deleted=True)
    return response
