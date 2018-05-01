# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unit tests for config_svc module."""

import unittest

from mock import Mock, patch

from proto import tracker_pb2
from services import template_svc
from tracker import tracker_bizobj
from tracker import tracker_constants


class TemplateServiceTest(unittest.TestCase):

  def setUp(self):
    self.cnxn = Mock()
    self.template_service = template_svc.TemplateService()


class UpdateTemplatesTest(TemplateServiceTest):

  def setUp(self):
    super(UpdateTemplatesTest, self).setUp()

    self.template_service.template_tbl.Select = Mock(
        return_value=[(23,), (45,)])
    self.template_service.template2label_tbl.Delete = Mock()
    self.template_service.template2component_tbl.Delete = Mock()
    self.template_service.template2admin_tbl.Delete = Mock()
    self.template_service.template2fieldvalue_tbl.Delete = Mock()
    self.template_service.template2approvalvalue_tbl.Delete = Mock()
    self.template_service.template2phase_tbl.Delete = Mock()
    self.template_service.template_tbl.Delete = Mock()
    self.template_service.template_tbl.InsertRows = Mock(return_value=[67, 89])
    self.template_service.template2label_tbl.InsertRows = Mock()
    self.template_service.template2component_tbl.InsertRows = Mock()
    self.template_service.template2admin_tbl.InsertRows = Mock()
    self.template_service.template2fieldvalue_tbl.InsertRows = Mock()
    self.template_service.template2phase_tbl.InsertRows = Mock()
    self.template_service.template2approvalvalue_tbl.InsertRows = Mock()

    self.default_template_rows = [(
          None,
          789,
          template_dict['name'],
          template_dict['content'],
          template_dict['summary'],
          template_dict.get('summary_must_be_edited'),
          None,
          template_dict['status'],
          template_dict.get('members_only', False),
          template_dict.get('owner_defaults_to_member', True),
          template_dict.get('component_required', False),
      ) for template_dict in tracker_constants.DEFAULT_TEMPLATES]
    self.default_templates = [
        template_svc.UnpackTemplate(t) for t in self.default_template_rows]

  def _assertTemplatesDeleted(self):
    self.template_service.template2label_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template2component_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template2admin_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template2fieldvalue_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template2approvalvalue_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template2phase_tbl.Delete.assert_called_once_with(
        self.cnxn, template_id=[23, 45], commit=False)
    self.template_service.template_tbl.Delete.assert_called_once_with(
        self.cnxn, project_id=789, commit=False)

  def _assertTemplatesInserted(self, fv_rows=[]):
    self.template_service.template_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE_COLS, self.default_template_rows,
            replace=True, commit=False, return_generated_ids=True)
    self.template_service.template2label_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2LABEL_COLS, [], ignore=True, commit=False)
    self.template_service.template2component_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2COMPONENT_COLS, [], commit=False)
    self.template_service.template2admin_tbl.InsertRows.\
        assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2ADMIN_COLS, [], commit=False)
    self.template_service.template2fieldvalue_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2FIELDVALUE_COLS, fv_rows, commit=False)
    self.template_service.template2phase_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2PHASE_COLS, [], commit=False)
    self.template_service.template2approvalvalue_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2APPROVALVALUE_COLS, [], commit=False)

  def testUpdateTemplates(self):
    self.template_service.TemplatesInProject = Mock(
        return_value=self.default_templates)

    config = tracker_bizobj.MakeDefaultProjectIssueConfig(789)
    templates = tracker_constants.DEFAULT_TEMPLATES

    self.template_service.UpdateTemplates(self.cnxn, config, templates)
    self._assertTemplatesDeleted()
    self._assertTemplatesInserted()

  def testUpdateTemplates_CustomFields(self):
    field_value = tracker_bizobj.MakeFieldValue(1, None, None, None, None,
        'www.google.com', False)
    self.default_templates[0].field_values = [field_value]
    self.template_service.TemplatesInProject = Mock(
        return_value=self.default_templates)

    config = tracker_bizobj.MakeDefaultProjectIssueConfig(789)
    templates = tracker_constants.DEFAULT_TEMPLATES

    self.template_service.UpdateTemplates(self.cnxn, config, templates)

    self._assertTemplatesDeleted()
    expected_fv_rows = [(89, 1, None, None, None, None, 'www.google.com')]
    self._assertTemplatesInserted(fv_rows=expected_fv_rows)


class CreateIssueTemplateDefTest(TemplateServiceTest):

  def setUp(self):
    super(CreateIssueTemplateDefTest, self).setUp()

    self.template_service.template_tbl.InsertRow = Mock(return_value=1)
    self.template_service.template2label_tbl.InsertRows = Mock()
    self.template_service.template2component_tbl.InsertRows = Mock()
    self.template_service.template2admin_tbl.InsertRows = Mock()
    self.template_service.template2fieldvalue_tbl.InsertRows = Mock()
    self.template_service.template2phase_tbl.InsertRow = Mock(return_value=81)
    self.template_service.template2approvalvalue_tbl.InsertRows = Mock()

  def testCreateIssueTemplateDef(self):
    fv = tracker_bizobj.MakeFieldValue(
        1, None, 'somestring', None, None, None, False)
    av_23 = tracker_pb2.ApprovalValue(
        approval_id=23, status=tracker_pb2.ApprovalStatus.NEEDS_REVIEW)
    av_24 = tracker_pb2.ApprovalValue(approval_id=24)
    approval_values = [av_23, av_24]
    phases = [tracker_pb2.Phase(
        name='Canary', approval_values=approval_values, rank=11)]

    actual_template_id = self.template_service.CreateIssueTemplateDef(
        self.cnxn, 789, 'template', 'content', 'summary', True, 'Available',
        True, True, True, owner_id=111L, labels=['label'], component_ids=[3],
        admin_ids=[222L], field_values=[fv], phases=phases)

    self.assertEqual(1, actual_template_id)

    self.template_service.template_tbl.InsertRow\
        .assert_called_once_with(self.cnxn, project_id=789, name='template',
            content='content', summary='summary', summary_must_be_edited=True,
            owner_id=111L, status='Available', members_only=True,
            owner_defaults_to_member=True, component_required=True, commit=False)
    self.template_service.template2label_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2LABEL_COLS,
            [(1, 'label')], commit=False)
    self.template_service.template2component_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2COMPONENT_COLS,
            [(1, 3)], commit=False)
    self.template_service.template2admin_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2ADMIN_COLS,
            [(1, 222L)], commit=False)
    self.template_service.template2fieldvalue_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2FIELDVALUE_COLS,
            [(1, 1, None, 'somestring', None, None, None)], commit=False)
    self.template_service.template2phase_tbl.InsertRow\
        .assert_called_once_with(self.cnxn, template_id=1, name='Canary',
            rank=11, commit=False)
    self.template_service.template2approvalvalue_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2APPROVALVALUE_COLS,
            [(23, 1, 81, 'needs_review'), (24, 1, 81, 'not_set')], commit=False)
    self.cnxn.Commit.assert_called_once_with()


class UpdateIssueTemplateDefTest(TemplateServiceTest):

  def setUp(self):
    super(UpdateIssueTemplateDefTest, self).setUp()

    self.template_service.template_tbl.Update = Mock()
    self.template_service.template2label_tbl.Delete = Mock()
    self.template_service.template2label_tbl.InsertRows = Mock()
    self.template_service.template2admin_tbl.Delete = Mock()
    self.template_service.template2admin_tbl.InsertRows = Mock()
    self.template_service.template2approvalvalue_tbl.Delete = Mock()
    self.template_service.template2phase_tbl.Delete = Mock()
    self.template_service.template2phase_tbl.InsertRow = Mock(return_value=1)
    self.template_service.template2approvalvalue_tbl.InsertRows = Mock()

  def testUpdateIssueTemplateDef(self):
    av_20 = tracker_pb2.ApprovalValue(approval_id=20)
    av_21 = tracker_pb2.ApprovalValue(approval_id=21)
    approval_values = [av_20, av_21]
    phases = [tracker_pb2.Phase(
        name='Canary', approval_values=approval_values, rank=11)]
    self.template_service.UpdateIssueTemplateDef(
        self.cnxn, 789, 1, content='content', summary='summary',
        component_required=True, labels=[], admin_ids=[111L],
        phases=phases)

    new_values = dict(
        content='content', summary='summary', component_required=True)
    self.template_service.template_tbl.Update\
        .assert_called_once_with(self.cnxn, new_values, id=1, commit=False)
    self.template_service.template2label_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2label_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2LABEL_COLS,
            [], commit=False)
    self.template_service.template2admin_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2admin_tbl.InsertRows\
        .assert_called_once_with(self.cnxn, template_svc.TEMPLATE2ADMIN_COLS,
            [(1, 111L)], commit=False)
    self.template_service.template2approvalvalue_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2phase_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2phase_tbl.InsertRow\
        .assert_called_once_with(self.cnxn, template_id=1, name='Canary',
            rank=11, commit=False)
    self.template_service.template2approvalvalue_tbl.InsertRows\
        .assert_called_once_with(self.cnxn,
            template_svc.TEMPLATE2APPROVALVALUE_COLS,
            [(20, 1, 1, 'not_set'), (21, 1, 1, 'not_set')], commit=False)
    self.cnxn.Commit.assert_called_once_with()


class DeleteTemplateTest(TemplateServiceTest):

  def testDeleteIssueTemplateDef(self):
    self.template_service.template2label_tbl.Delete = Mock()
    self.template_service.template2component_tbl.Delete = Mock()
    self.template_service.template2admin_tbl.Delete = Mock()
    self.template_service.template2fieldvalue_tbl.Delete = Mock()
    self.template_service.template2approvalvalue_tbl.Delete = Mock()
    self.template_service.template2phase_tbl.Delete = Mock()
    self.template_service.template_tbl.Delete = Mock()

    self.template_service.DeleteIssueTemplateDef(self.cnxn, 789, 1)

    self.template_service.template2label_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2component_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2admin_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2fieldvalue_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2approvalvalue_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template2phase_tbl.Delete\
        .assert_called_once_with(self.cnxn, template_id=1, commit=False)
    self.template_service.template_tbl.Delete\
        .assert_called_once_with(self.cnxn, id=1, commit=False)
    self.cnxn.Commit.assert_called_once_with()
