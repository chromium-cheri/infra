# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""TODO(CL): Docs
"""

import collections
import logging

from google.appengine.api import memcache

import settings
from framework import exceptions
from framework import sql
from proto import tracker_pb2
from services import caches
from services import project_svc
from tracker import tracker_bizobj
from tracker import tracker_constants


TEMPLATE_COLS = [
    'id', 'project_id', 'name', 'content', 'summary', 'summary_must_be_edited',
    'owner_id', 'status', 'members_only', 'owner_defaults_to_member',
    'component_required']
TEMPLATE2LABEL_COLS = ['template_id', 'label']
TEMPLATE2COMPONENT_COLS = ['template_id', 'component_id']
TEMPLATE2ADMIN_COLS = ['template_id', 'admin_id']
TEMPLATE2FIELDVALUE_COLS = [
    'template_id', 'field_id', 'int_value', 'str_value', 'user_id',
    'date_value', 'url_value']
TEMPLATE2PHASE_COLS = ['id', 'template_id', 'name', 'rank']
TEMPLATE2APPROVALVALUE_COLS = [
    'approval_id', 'template_id', 'phase_id', 'status']


TEMPLATE_TABLE_NAME = 'Template'
TEMPLATE2LABEL_TABLE_NAME = 'Template2Label'
TEMPLATE2ADMIN_TABLE_NAME = 'Template2Admin'
TEMPLATE2COMPONENT_TABLE_NAME = 'Template2Component'
TEMPLATE2FIELDVALUE_TABLE_NAME = 'Template2FieldValue'
PROJECTISSUECONFIG_TABLE_NAME = 'ProjectIssueConfig'
TEMPLATE2PHASE_TABLE_NAME = 'Template2Phase'
TEMPLATE2APPROVALVALUE_TABLE_NAME = 'Template2ApprovalValue'


class TemplateService():

  def __init__(self):
    self.template_tbl = sql.SQLTableManager(TEMPLATE_TABLE_NAME)
    self.template2label_tbl = sql.SQLTableManager(TEMPLATE2LABEL_TABLE_NAME)
    self.template2component_tbl = sql.SQLTableManager(
        TEMPLATE2COMPONENT_TABLE_NAME)
    self.template2admin_tbl = sql.SQLTableManager(TEMPLATE2ADMIN_TABLE_NAME)
    self.template2fieldvalue_tbl = sql.SQLTableManager(
        TEMPLATE2FIELDVALUE_TABLE_NAME)
    self.template2phase_tbl = sql.SQLTableManager(
        TEMPLATE2PHASE_TABLE_NAME)
    self.template2approvalvalue_tbl = sql.SQLTableManager(
        TEMPLATE2APPROVALVALUE_TABLE_NAME)

  def UpdateTemplates(self, cnxn, config, templates):
    """Update the templates in a project.

    Args:
      cnxn: connection to SQL database.
      config: a ProjectIssueConfig.
      templates: a list of TemplateDefs to update.
    """
    # Delete dependent rows of existing templates.  It is all rewritten below.
    template_id_rows = self.template_tbl.Select(
      cnxn, cols=['id'], project_id=config.project_id)
    template_ids = [row[0] for row in template_id_rows]
    self.template2label_tbl.Delete(
      cnxn, template_id=template_ids, commit=False)
    self.template2component_tbl.Delete(
      cnxn, template_id=template_ids, commit=False)
    self.template2admin_tbl.Delete(
      cnxn, template_id=template_ids, commit=False)
    self.template2fieldvalue_tbl.Delete(
      cnxn, template_id=template_ids, commit=False)
    self.template2approvalvalue_tbl.Delete(
        cnxn, template_id=template_ids, commit=False)
    self.template2phase_tbl.Delete(
        cnxn, template_id=template_ids, commit=False)
    self.template_tbl.Delete(
      cnxn, project_id=config.project_id, commit=False)

    # Now, update existing ones and add new ones.
    template_rows = []
    project_templates = self.TemplatesInProject(cnxn, config)
    for template in project_templates:
      row = (template.template_id,
             config.project_id,
             template.name,
             template.content,
             template.summary,
             template.summary_must_be_edited,
             template.owner_id or None,
             template.status,
             template.members_only,
             template.owner_defaults_to_member,
             template.component_required)
      template_rows.append(row)

    # Maybe first insert ones that have a template_id and then insert new ones
    # separately.
    generated_ids = self.template_tbl.InsertRows(
        cnxn, TEMPLATE_COLS, template_rows, replace=True, commit=False,
        return_generated_ids=True)
    logging.info('generated_ids is %r', generated_ids)
    for template in project_templates:
      if not template.template_id:
        # Get IDs from the back of the list because the original template IDs
        # have already been added to template_rows.
        template.template_id = generated_ids.pop()

    template2label_rows = []
    template2component_rows = []
    template2admin_rows = []
    template2fieldvalue_rows = []
    template2phase_rows = []
    template2approvalvalue_rows = []
    for template in project_templates:
      for label in template.labels:
        if label:
          template2label_rows.append((template.template_id, label))
      for component_id in template.component_ids:
        template2component_rows.append((template.template_id, component_id))
      for admin_id in template.admin_ids:
        template2admin_rows.append((template.template_id, admin_id))
      for fv in template.field_values:
        template2fieldvalue_rows.append(
            (template.template_id, fv.field_id, fv.int_value, fv.str_value,
             fv.user_id or None, fv.date_value, fv.url_value))
      for phase in template.phases:
        template2phase_rows.append(
            (phase.phase_id, template.template_id, phase.name, phase.rank))
        for av in phase.approval_values:
          template2approvalvalue_rows.append(
              (av.approval_id, template.template_id, phase.phase_id, av.status.name.lower()))

    # TODO(CL): Is this ignore=True here inconsistent?
    self.template2label_tbl.InsertRows(
        cnxn, TEMPLATE2LABEL_COLS, template2label_rows, ignore=True,
        commit=False)
    self.template2component_tbl.InsertRows(
        cnxn, TEMPLATE2COMPONENT_COLS, template2component_rows, commit=False)
    self.template2admin_tbl.InsertRows(
        cnxn, TEMPLATE2ADMIN_COLS, template2admin_rows, commit=False)
    self.template2fieldvalue_tbl.InsertRows(
        cnxn, TEMPLATE2FIELDVALUE_COLS, template2fieldvalue_rows, commit=False)
    self.template2phase_tbl.InsertRows(
        cnxn, TEMPLATE2PHASE_COLS, template2phase_rows, commit=False)
    self.template2approvalvalue_tbl.InsertRows(
        cnxn, TEMPLATE2APPROVALVALUE_COLS, template2approvalvalue_rows, commit=False)
    # TODO(CL): See where commit is called after all this

  def CreateIssueTemplateDef(
      self, cnxn, project_id, name, content, summary, summary_must_be_edited,
      status, members_only, owner_defaults_to_member, component_required,
      owner_id=None, labels=None, component_ids=None, admin_ids=None,
      field_values=None, phases=None):
    """Create a new issue template definition with the given info.

    Args:
      cnxn:connection to SQL database.
      project_id: int ID of the current project.
      name: name of the new issue template.
      content: string content of the issue template.
      summary: string summary of the issue template.
      summary_must_be_edited: True if the summary must be edited when this
          issue template is used to make a new issue.
      status: string default status of a new issue created with this template.
      members_only: True if only members can view this issue template.
      owner_defaults_to_member: True is issue owner should be set to member
          creating the issue.
      component_required: True if a component is required.
      owner_id: user_id of default owner, if any.
      labels: list of string labels for the new issue, if any.
      component_ids: list of component_ids, if any.
      admin_ids: list of admin_ids, if any.
      field_values: list of FieldValue PBs, if any.
      phases: list of Phase PBs, if any.

    Returns:
      Integer template_id of the new issue template definition.
    """

    template_id = self.template_tbl.InsertRow(
        cnxn, project_id=project_id, name=name, content=content,
        summary=summary, summary_must_be_edited=summary_must_be_edited,
        owner_id=owner_id, status=status, members_only=members_only,
        owner_defaults_to_member=owner_defaults_to_member,
        component_required=component_required, commit=False)

    if labels:
      self.template2label_tbl.InsertRows(
          cnxn, TEMPLATE2LABEL_COLS, [(template_id, label) for label in labels],
          commit=False)
    if component_ids:
      self.template2component_tbl.InsertRows(
          cnxn, TEMPLATE2COMPONENT_COLS, [(template_id, c_id) for
                                          c_id in component_ids], commit=False)
    if admin_ids:
      self.template2admin_tbl.InsertRows(
          cnxn, TEMPLATE2ADMIN_COLS, [(template_id, admin_id) for
                                      admin_id in admin_ids], commit=False)
    if field_values:
      self.template2fieldvalue_tbl.InsertRows(
          cnxn, TEMPLATE2FIELDVALUE_COLS, [
              (template_id, fv.field_id, fv.int_value, fv.str_value, fv.user_id,
               fv.date_value, fv.url_value) for fv in field_values],
          commit=False)

    if phases:
      for phase in phases:
        phase_id = self.template2phase_tbl.InsertRow(
            cnxn, template_id=template_id, name=phase.name,
            rank=phase.rank, commit=False)
        self.template2approvalvalue_tbl.InsertRows(
            cnxn, TEMPLATE2APPROVALVALUE_COLS,
            [(av.approval_id, template_id, phase_id, av.status.name.lower())
             for av in phase.approval_values],
            commit=False)

    cnxn.Commit()
    # TODO(CL): Invalidate memcache keys for TemplateSet
    # TODO(CL): Reinstate
    # self.InvalidateMemcacheForEntireProject(project_id)
    return template_id

  def UpdateIssueTemplateDef(
      self, cnxn, project_id, template_id, name=None, content=None,
      summary=None, summary_must_be_edited=None, status=None, members_only=None,
      owner_defaults_to_member=None, component_required=None, owner_id=None,
      labels=None, component_ids=None, admin_ids=None, field_values=None,
      phases=None):
    """Update an existing issue template definition with the given info.

    Args:
      cnxn:connection to SQL database.
      project_id: int ID of the current project.
      template_id: int ID of the issue template to update.
      name: updated name of the new issue template.
      content: updated string content of the issue template.
      summary: updated string summary of the issue template.
      summary_must_be_edited: True if the summary must be edited when this
          issue template is used to make a new issue.
      status: updated string default status of a new issue created with this
          template.
      members_only: True if only members can view this issue template.
      owner_defaults_to_member: True is issue owner should be set to member
          creating the issue.
      component_required: True if a component is required.
      owner_id: updated user_id of default owner, if any.
      labels: updated list of string labels for the new issue, if any.
      component_ids: updated list of component_ids, if any.
      admin_ids: updated list of admin_ids, if any.
      field_values: updated list of FieldValue PBs, if any.
      phases: updated list of Phase PBs, if any.
    """
    new_values = {}
    if name is not None:
      new_values['name'] = name
    if content is not None:
      new_values['content'] = content
    if summary is not None:
      new_values['summary'] = summary
    if summary_must_be_edited is not None:
      new_values['summary_must_be_edited'] = bool(summary_must_be_edited)
    if status is not None:
      new_values['status'] = status
    if members_only is not None:
      new_values['members_only'] = bool(members_only)
    if owner_defaults_to_member is not None:
      new_values['owner_defaults_to_member'] = bool(owner_defaults_to_member)
    if component_required is not None:
      new_values['component_required'] = bool(component_required)
    if owner_id is not None:
      new_values['owner_id'] = owner_id

    self.template_tbl.Update(cnxn, new_values, id=template_id, commit=False)

    if labels is not None:
      self.template2label_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      self.template2label_tbl.InsertRows(
          cnxn, TEMPLATE2LABEL_COLS, [(template_id, label) for label in labels],
          commit=False)
    if component_ids is not None:
      self.template2component_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      self.template2component_tbl.InsertRows(
          cnxn, TEMPLATE2COMPONENT_COLS, [(template_id, c_id) for
                                          c_id in component_ids],
          commit=False)
    if admin_ids is not None:
      self.template2admin_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      self.template2admin_tbl.InsertRows(
          cnxn, TEMPLATE2ADMIN_COLS, [(template_id, admin_id) for
                                      admin_id in admin_ids],
          commit=False)
    if field_values is not None:
      self.template2fieldvalue_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      self.template2fieldvalue_tbl.InsertRows(
          cnxn, TEMPLATE2FIELDVALUE_COLS, [
              (template_id, fv.field_id, fv.int_value, fv.str_value, fv.user_id,
               fv.date_value, fv.url_value) for fv in field_values],
          commit=False)
    if phases is not None:
      self.template2approvalvalue_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      self.template2phase_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
      for phase in phases:
        phase_id = self.template2phase_tbl.InsertRow(
            cnxn, template_id=template_id, name=phase.name, rank=phase.rank,
            commit=False)
        self.template2approvalvalue_tbl.InsertRows(
            cnxn, TEMPLATE2APPROVALVALUE_COLS,
            [(av.approval_id, template_id, phase_id, av.status.name.lower())
             for av in phase.approval_values], commit=False)

    cnxn.Commit()
    # TODO(CL): Invalidate memcache keys for TemplateSet
    # TODO(CL): Reinstate
    # self.InvalidateMemcacheForEntireProject(project_id)

  def DeleteIssueTemplateDef(self, cnxn, project_id, template_id):
    """Delete the specified issue template definition."""
    # TODO(jojwang): monorail:3241, soft delete may be required for launch
    # process templates
    self.template2label_tbl.Delete(cnxn, template_id=template_id, commit=False)
    self.template2component_tbl.Delete(
        cnxn, template_id=template_id, commit=False)
    self.template2admin_tbl.Delete(cnxn, template_id=template_id, commit=False)
    self.template2fieldvalue_tbl.Delete(
        cnxn, template_id=template_id, commit=False)
    self.template2approvalvalue_tbl.Delete(
        cnxn, template_id=template_id, commit=False)
    self.template2phase_tbl.Delete(
          cnxn, template_id=template_id, commit=False)
    self.template_tbl.Delete(cnxn, id=template_id, commit=False)

	# TODO(CL): Invalidate memcache keys for TemplateSet
    cnxn.Commit()
    # TODO(CL): Reinstate
    # self.InvalidateMemcacheForEntireProject(project_id)

  # TODO(CL): Unit test this
  def ExpungeProjectTemplates(self):
    # TODO(CL): keep these?
    template_id_rows = self.template_tbl.Select(
        cnxn, cols=['id'], project_id=project_id)
    template_ids = [row[0] for row in template_id_rows]
    self.template2label_tbl.Delete(cnxn, template_id=template_ids)
    self.template2component_tbl.Delete(cnxn, template_id=template_ids)
    # TODO(CL): Do the other template join tables need to be deleted here?
    self.template_tbl.Delete(cnxn, project_id=project_id)


def UnpackTemplate(template_row):
  """Partially construct a template object using info from a DB row."""
  (template_id, project_id, name, content, summary,
   summary_must_be_edited, owner_id, status,
   members_only, owner_defaults_to_member, component_required) = template_row
  template = tracker_pb2.TemplateDef()
  template.template_id = template_id
  template.name = name
  template.content = content
  template.summary = summary
  template.summary_must_be_edited = bool(
      summary_must_be_edited)
  template.owner_id = owner_id or 0
  template.status = status
  template.members_only = bool(members_only)
  template.owner_defaults_to_member = bool(owner_defaults_to_member)
  template.component_required = bool(component_required)

  return template
