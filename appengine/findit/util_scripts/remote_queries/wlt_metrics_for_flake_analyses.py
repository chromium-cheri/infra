# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


from collections import defaultdict
from datetime import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb

from libs import analysis_status
from libs import time_util
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake_culprit import FlakeCulprit


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableFinditRemoteApi()
  start = datetime(2018, 6, 1, 0, 0, 0)
  cursor = None
  more = True

  total_number = 0
  numbers_by_status = defaultdict(int)
  numbers_by_errors = defaultdict(int)
  numbers_with_finding = defaultdict(set)
  numbers_has_culprit = 0 # tracks number of analyses have culprits
  numbers_action = defaultdict(set)

  total_wlt_number = 0
  numbers_wlt_by_status = defaultdict(int)
  numbers_wlt_by_errors = defaultdict(int)
  numbers_wlt_with_finding = defaultdict(set)
  numbers_wlt_has_culprit = 0 # tracks number of analyses have culprits
  numbers_wlt_action = defaultdict(set)

  query = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time >= start)
  while more:
    fa_analyses, cursor, more = query.fetch_page(
        100, start_cursor=cursor)
    for fa_analysis in fa_analyses:
      builder_str = '%s/%s' % (
          fa_analysis.original_master_name, fa_analysis.original_builder_name)
      if fa_analysis.canonical_step_name == 'webkit_layout_tests':
        total_wlt_number += 1

        numbers_wlt_by_status[analysis_status.STATUS_TO_DESCRIPTION.get(
            fa_analysis.status, 'None')] += 1

        if fa_analysis.error:
          numbers_wlt_by_errors[json.dumps(fa_analysis.error)] += 1

        if fa_analysis.suspected_flake_build_number:
          numbers_wlt_with_finding['suspect_build'].add(
            '%s/%d' % (builder_str, fa_analysis.suspected_flake_build_number))
        if fa_analysis.culprit_urlsafe_key:
          culprit = ndb.Key(urlsafe=fa_analysis.culprit_urlsafe_key).get()
          if culprit:
            if fa_analysis.culprit_urlsafe_key not in numbers_wlt_with_finding[
              'culprit']:
              print '----------------'
              print fa_analysis.key.urlsafe()
              print culprit.revision
            if culprit.revert_submission_status == analysis_status.COMPLETED:
              numbers_wlt_action['has_committed_revert'].add(
                fa_analysis.culprit_urlsafe_key)
            elif culprit.revert_status == analysis_status.COMPLETED:
              numbers_wlt_action['has_created_revert'].add(
                fa_analysis.culprit_urlsafe_key)
            elif culprit.cr_notification_status == analysis_status.COMPLETED:
              numbers_wlt_action['has_notified_culprit'].add(
                fa_analysis.culprit_urlsafe_key)
          numbers_wlt_with_finding['culprit'].add(
              fa_analysis.culprit_urlsafe_key)
          numbers_wlt_has_culprit += 1

        if fa_analysis.has_attempted_filing:
          numbers_wlt_action['has_attempted_filing'].add(fa_analysis.bug_id)
        if fa_analysis.has_commented_on_bug:
          numbers_wlt_action['has_commented_on_bug'].add(fa_analysis.bug_id)
        if fa_analysis.has_commented_on_cl:
          numbers_wlt_action['has_commented_on_cl'].add(
              fa_analysis.culprit_urlsafe_key)
        if fa_analysis.has_created_autorevert:
          numbers_wlt_action['has_created_autorevert'].add(
              fa_analysis.culprit_urlsafe_key)
        if fa_analysis.has_filed_bug:
          numbers_wlt_action['has_filed_bug'].add(fa_analysis.bug_id)
        if fa_analysis.has_submitted_autorevert:
          numbers_wlt_action['has_submitted_autorevert'].add(
              fa_analysis.culprit_urlsafe_key)

      else:
        total_number += 1

        numbers_by_status[analysis_status.STATUS_TO_DESCRIPTION.get(
            fa_analysis.status, 'None')] += 1

        if fa_analysis.error:
          numbers_by_errors[json.dumps(fa_analysis.error)] += 1

        if fa_analysis.suspected_flake_build_number:
          numbers_with_finding['suspect_build'].add(
            '%s/%d' % (builder_str, fa_analysis.suspected_flake_build_number))
        if fa_analysis.culprit_urlsafe_key:
          numbers_with_finding['culprit'].add(fa_analysis.culprit_urlsafe_key)
          numbers_has_culprit += 1

          culprit = ndb.Key(urlsafe=fa_analysis.culprit_urlsafe_key).get()
          if culprit:
            if culprit.revert_submission_status == analysis_status.COMPLETED:
              numbers_action['has_committed_revert'].add(
                fa_analysis.culprit_urlsafe_key)
            elif culprit.revert_status == analysis_status.COMPLETED:
              numbers_action['has_created_revert'].add(
                fa_analysis.culprit_urlsafe_key)
            elif culprit.cr_notification_status == analysis_status.COMPLETED:
              numbers_action['has_notified_culprit'].add(
                fa_analysis.culprit_urlsafe_key)

        if fa_analysis.has_attempted_filing:
          numbers_action['has_attempted_filing'].add(fa_analysis.bug_id)
        if fa_analysis.has_commented_on_bug:
          numbers_action['has_commented_on_bug'].add(fa_analysis.bug_id)
        if fa_analysis.has_commented_on_cl:
          numbers_action['has_commented_on_cl'].add(
              fa_analysis.culprit_urlsafe_key)
        if fa_analysis.has_created_autorevert:
          numbers_action['has_created_autorevert'].add(
              fa_analysis.culprit_urlsafe_key)
        if fa_analysis.has_filed_bug:
          numbers_action['has_filed_bug'].add(fa_analysis.bug_id)
        if fa_analysis.has_submitted_autorevert:
          numbers_action['has_submitted_autorevert'].add(
              fa_analysis.culprit_urlsafe_key)


  print 'Data since %s' % time_util.FormatDatetime(start)
  print 'Data for non wlt'
  print 'total_number', total_number
  print 'numbers_by_status'
  print json.dumps(numbers_by_status, indent=2)
  print 'numbers_by_errors'
  print json.dumps(numbers_by_errors, indent=2)
  print 'numbers_has_culprit'
  print numbers_has_culprit
  print 'numbers_with_finding'
  for status, content in numbers_with_finding.iteritems():
    print status, len(content)
  print 'numbers_action'
  for status, content in numbers_action.iteritems():
    print status, len(content)
  print '____________________'
  print 'Data for wlt'
  print 'total_number', total_wlt_number
  print 'numbers_by_status'
  print json.dumps(numbers_wlt_by_status, indent=2)
  print 'numbers_by_errors'
  print json.dumps(numbers_wlt_by_errors, indent=2)
  print 'numbers_wlt_has_culprit'
  print numbers_wlt_has_culprit
  print 'numbers_with_finding'
  for status, content in numbers_wlt_with_finding.iteritems():
    print status, len(content)
  print 'numbers_action'
  for status, content in numbers_wlt_action.iteritems():
    print status, len(content)
  print


