# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""FLT task to be manually triggered to convert launch issues."""
import logging
import settings

from businesslogic import work_env
from framework import permissions
from framework import exceptions
from framework import jsonfeed
from tracker import template_helpers


# TODO(BEFORE-LAUNCH): CONFIRM NO QUERY RESULTS IN MORE THAN conver_num ISSUES.
convert_num = 300

default_query = ('Type=Launch ' +
                 'Rollout-Type=Default OS=Windows,Mac,Linux,Android,iOS')
can = 2  # Search Open issues only
# Ensure empty group_by_spec and sort_spec so issues are sorted by 'ID'.
group_by_spec = ''
sort_spec = ''

approvals_to_labels = {
    'Chrome-Accessibility': 'Launch-Accessibility-',
    'Chrome-Leadership-Exp': 'Launch-Exp-Leadership-',
    'Chrome-Leadership-Full': 'Launch-Leadership-',
    'Chrome-Legal': 'Launch-Legal-',
    'Chrome-Privacy': 'Launch-Privacy-',
    'Chrome-Security': 'Launch-Security-',
    'Chrome-Test': 'Launch-Test-',
    'Chrome-UX': 'Launch-UI-',
    }

# 'NotReviewed' not included because this should be converted to
# the template approval's default value, eg NOT_SET OR NEEDS_REVIEW
value_to_status = {
    'ReviewRequested': tracker_pb2.ApprovalStatus.REVIEW_REQUESTED,
    'NeedInfo': tracker_pb2.ApprovalStatus.NEED_INFO,
    'Yes': tracker_pb2.ApprovalStatus.APPROVED,
    'No': tracker_pb2.ApprovalStatus.NOT_APPROVED,
    'NA': tracker_pb2.ApprovalStatus.NA,
    }

review_labels_re = approvals_to_labels.values().join('|')

class FLTConvertTask(jsonfeed.InternalTask):
  """FLTConvert converts current Type=Launch issues into Type=FLT-Launch."""


  def AssertBasePermission(self, mr):
    super(FLTConvertTask, self).AssertBasePermission(mr)
    if not mr.auth.user_pb.is_site_admin:
      raise permissions.PermissionException(
          'Only site admins may trigger conversion job')
    if settings.app_id != 'monorail-staging':
      raise exceptions.ActionNotSupported(
          'Launch issues conversion only allowed in staging.')

  def HandleRequest(self, mr):
    """Convert Type=Launch issues to new Type=FLT-Launch issues."""
    project = self.services.project.GetProjectByName(mr.cnxn, 'chromium')
    config = self.services.project.GetProjectConfig(mr.cnxn, project.project_id)
    default_start = mr.GetIntParam('defaultstart', 0)
    template = self.services.template.GetTemplateByName(
        mr.cnxn, 'Chrome Default Launch', proj.project_id)
    approval_values, _phases = template_helpers.FilterApprovalsAndPhases(
        template.approval_values, template.phases, config)

    # Convert default launch issues
    with work_env.WorkEnv(mr, self.services) as we:
      pipeline = we.ListIssues(
          default_query, ['chromium'], self.mr.auth.user_id, convert_num,
          default_start, [], can, group_by_spec, sort_spec, False)
      for _, issue in enumerate(pipeline.allowed_results):
        # TODO(BEFORE-LAUNCH): REMOVE local_id condition
        # During development, only convert issue whose
        # local_id was explicitly passed in url params
        if issue.local_id == mr.local_id:
          _issue_approvals = ConvertUserFields(issue, approval_values, config)



    return {
        'error': 'add error here',
        'local_id': mr.local_id,
        # if an error occurred, track where to set next run's default_start
        'default_stop': default_stop,
        }


def ConvertLaunchLabels(issue, approvals, config):
  label_values = {}
  for label in issue.labels:
    launch_prefix = re.findall(review_labels_re, label)
    if launch_prefix:
      value = re.split(launch_prefix[0], label)
      label_values[launch_prefix] = value

  field_names_dict = {fd.field_id: fd.field_name for fd in config.field_defs}
  for approval in approvals:
    approval_name = field_names_dict.get(approval_id, '')
    old_prefix = approvals_to_labels.get(approval_name)
    label_value = lable_values.get(old_prefix, '')
    approval.status = value_to_status.get(label_value, approval.status)

  return approvals
