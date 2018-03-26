# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

from api import monorail_servicer
from api.api_proto import projects_pb2
from api.api_proto import projects_prpc_pb2


class ProjectsServicer(monorail_servicer.MonorailServicer):
  """Handle API requests related to Project objects.
  """

  DESCRIPTION = projects_prpc_pb2.ProjectsServiceDescription

  @monorail_servicer.monorail_v2_api_method()
  def ListProjects(self, mr, request):
    return self.DoListProjects(mr, request)

  def DoListProjects(self, _mr, request):
    assert isinstance(request, projects_pb2.ListProjectsRequest)
    response = projects_pb2.ListProjectsResponse()
    # Return example data for now
    response.projects.extend([
        projects_pb2.Project(name='One'),
        projects_pb2.Project(name='Two')])
    response.next_page_token = 'next...'
    return response

  @monorail_servicer.monorail_v2_api_method()
  def UpdateProjectConfiguredLabels(self, mr, request):
    return self.DoUpdateProjectConfiguredLabels(mr, request)

  def DoUpdateProjectConfiguredLabels(self, _mr, request):
    assert isinstance(
        request, projects_pb2.UpdateProjectConfiguredLabelsRequest)
    assert request.project
    response = projects_pb2.Labels()
    # Return example data for now
    response.labels.extend([
        projects_pb2.Label(name='Priority-Critical', rank=1),
        projects_pb2.Label(name='Priority-High', rank=2),
        projects_pb2.Label(name='Priority-Medium', rank=3),
        projects_pb2.Label(name='Priority-Low', rank=4)])
    return response

  @monorail_servicer.monorail_v2_api_method()
  def PatchProjectConfiguredLabels(self, mr, request):
    return self.DoPatchProjectConfiguredLabels(mr, request)

  def DoPatchProjectConfiguredLabels(self, _mr, request):
    assert isinstance(
        request, projects_pb2.PatchProjectConfiguredLabelsRequest)
    assert request.project
    response = projects_pb2.Labels()
    # Return example data for now
    response.labels.extend([
        projects_pb2.Label(name='Priority-Critical', rank=1),
        projects_pb2.Label(name='Priority-High', rank=2),
        projects_pb2.Label(name='Priority-Medium', rank=3),
        projects_pb2.Label(name='Priority-Low', rank=4)])
    return response
