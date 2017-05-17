# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Creates an html report page of individual revert CL stats."""

from datetime import datetime
import os
import sys


_FINDIT_DIR = os.path.join(os.path.dirname(__file__),
                           os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from libs import time_util
from local_libs import remote_api
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import suspected_cl_util


NOT_AVAILABLE = 'N/A'
_FINDIT_CULPRIT_URL_TEMPLATE = (
    'https://findit-for-me.appspot.com/waterfall/culprit?key=%s')


def _GetSuspectedCLsWithRevertsWithinDateRange(start_date, end_date, page_size):
  suspected_cls_with_reverts = []
  more = True
  cursor = None

  while more:
    suspected_cls, cursor, more = WfSuspectedCL.query(
        WfSuspectedCL.identified_time >= start_date,
        WfSuspectedCL.identified_time < end_date).fetch_page(
            page_size, start_cursor=cursor)
    for suspected_cl in suspected_cls:
      if suspected_cl.revert_cl or suspected_cl.should_be_reverted:
        suspected_cls_with_reverts.append(suspected_cl)

  return suspected_cls_with_reverts


def _CategorizeSuspectedCLs(suspected_cls_with_reverts):
  findit_faster = []
  findit_slower = []
  false_positives = []

  for suspected_cl in suspected_cls_with_reverts:
    revert_cl = suspected_cl.revert_cl
    sheriff_action_time = suspected_cl.sheriff_action_time

    if not sheriff_action_time:
      false_positives.append(suspected_cl)
    elif revert_cl:
      if revert_cl.created_time < sheriff_action_time:
        findit_faster.append(suspected_cl)
      else:
        findit_slower.append(suspected_cl)
    elif suspected_cl.should_be_reverted:
      findit_slower.append(suspected_cl)

  return {
      'findit_faster': findit_faster,
      'findit_slower': findit_slower,
      'false_positives': false_positives
  }


def _GenerateCulpritUrl(suspected_cl):
  return _FINDIT_CULPRIT_URL_TEMPLATE % suspected_cl.key.urlsafe()


def _GenerateHtmlReport(categorized_suspected_cls, start_date, end_date):
  html = """
      <!DOCTYPE html>
      <html>
      <body>
      <script>
      function sortTable(tableId, column) {
        var table, rows, switching, i, x, y, shouldSwitch, dir, switchcount = 0;
        table = document.getElementById(tableId);
        switching = true;
        dir = "asc"; 

        while (switching) {
          switching = false;
          rows = table.getElementsByTagName("tr");
          for (i = 1; i < (rows.length - 1); i++) {
            shouldSwitch = false;
            x = rows[i].getElementsByTagName("td")[column];
            y = rows[i + 1].getElementsByTagName("TD")[column];

            if (dir == "asc") {
              if (x.innerHTML.toLowerCase() > y.innerHTML.toLowerCase()) {
                shouldSwitch = true;
                break;
              }
            } else if (dir == "desc") {
              if (x.innerHTML.toLowerCase() < y.innerHTML.toLowerCase()) {
                shouldSwitch= true;
                break;
              }
            }
          }
          if (shouldSwitch) {
            rows[i].parentNode.insertBefore(rows[i + 1], rows[i]);
            switching = true;
            switchcount ++;      
          } else {
            if (switchcount == 0 && dir == "asc") {
              dir = "desc";
              switching = true;
            }
          }
        }
      }
      </script>
      <style>
        table {
          border-collapse: collapse;
          border: 1px solid gray;
        }
        table td, th {
          border: 1px solid gray;
        }
      </style>"""

  html += '<b>Revert CLs Created by Findit from %s to %s (%s days)</b>' % (
      str(start_date), str(end_date), (end_date - start_date).days)
  html += '<br>'

  findit_faster = categorized_suspected_cls['findit_faster']
  findit_slower = categorized_suspected_cls['findit_slower']
  false_positives = categorized_suspected_cls['false_positives']

  if findit_slower:
    html += '<br>'
    html += '<b>Findit slower</b>'
    html += """
        <table id='findit_slower'>
          <tr>
            <th onclick="sortTable('findit_slower', 0)">Code review url</th>
            <th onclick="sortTable('findit_slower', 1)">Findit Culprit</th>
            <th onclick="sortTable('findit_slower', 2)">Sheriff action time</th>
            <th onclick="sortTable('findit_slower', 3)">Findit revert time</th>
            <th onclick="sortTable('findit_slower', 4)">Time delta</th>
          </tr>"""

    for suspected_cl in findit_slower:
      code_review_url = suspected_cl_util.GetCulpritInfo(
          suspected_cl.repo_name, suspected_cl.revision)['code_review_url']
      culprit_url = _GenerateCulpritUrl(suspected_cl)
      html += '<tr>'
      html += '<td>'
      html += ('<a href=%s target="_blank">%s</a>' %
               (code_review_url, code_review_url))
      html += '</td>'
      html += '<td>'
      html += '<a href=%s target="_blank">link</a>' % culprit_url
      html += '</td>'
      html += ('<td>' +
               time_util.FormatDatetime(suspected_cl.sheriff_action_time) +
               '</td>')

      if suspected_cl.should_be_reverted:
        findit_time = (suspected_cl.cr_notification_time or
                       suspected_cl.updated_time.created_time)
        html += ('<td>' +
                 time_util.FormatDatetime(findit_time) +
                 '</td>')
        html += ('<td>' +
                 time_util.FormatTimedelta(
                     findit_time - suspected_cl.sheriff_action_time) + '</td>')
      html += '</tr>'
    html += '</table>'

  if findit_faster:
    html += '<br>'
    html += '<b>Findit faster</b>'
    html += """
        <table id='findit_faster'>
          <tr>
            <th onclick="sortTable('findit_faster', 0)">Code review url</th>
            <th onclick="sortTable('findit_faster', 1)">Findit Culprit</th>
            <th onclick="sortTable('findit_faster', 2)">Sheriff action time</th>
            <th onclick="sortTable('findit_faster', 3)">Findit revert time</th>
            <th onclick="sortTable('findit_faster', 4)">Time delta</th>
          </tr>"""

    for suspected_cl in findit_faster:
      code_review_url = suspected_cl_util.GetCulpritInfo(
          suspected_cl.repo_name, suspected_cl.revision)['code_review_url']
      culprit_url = _GenerateCulpritUrl(suspected_cl)
      html += '<tr>'
      html += '<td>'
      html += ('<a href=%s target="_blank">%s</a>' %
               (code_review_url, code_review_url))
      html += '</td>'
      html += '<td>'
      html += '<a href=%s target="_blank">link</a>' % culprit_url
      html += '</td>'
      html += ('<td>' +
               time_util.FormatDatetime(suspected_cl.sheriff_action_time) +
               '</td>')
      html += ('<td>' +
               time_util.FormatDatetime(suspected_cl.revert_cl.created_time) +
               '</td>')
      html += ('<td>' +
               time_util.FormatTimedelta(
                   suspected_cl.sheriff_action_time -
                   suspected_cl.revert_cl.created_time) + '</td>')
      html += '</tr>'
    html += '</table>'

  if false_positives:
    html += '<br>'
    html += '<b>False Positives</b>'
    html += """<table>
                  <tr>
                    <th>Code review url</th>
                    <th>Findit Culprit</th>
                  </tr>"""

    for suspected_cl in false_positives:
      code_review_url = suspected_cl_util.GetCulpritInfo(
          suspected_cl.repo_name, suspected_cl.revision)['code_review_url']
      culprit_url = _GenerateCulpritUrl(suspected_cl)
      html += '<tr>'
      html += '<td>'
      html += ('<a href=%s target="_blank">%s</a>' %
               (code_review_url, code_review_url))
      html += '</td>'
      html += '<td>'
      html += '<a href=%s target="_blank">link</a>' % culprit_url
      html += '</td>'
      html += '</tr>'
    html += '</table>'

  html += '</body>'
  html += '</html>'

  return html


def _WriteReport(report_html):
  findit_tmp_dir = os.environ.get('TMP_DIR')
  if not findit_tmp_dir:
    findit_tmp_dir = os.getcwd()

  report_path = os.path.join(findit_tmp_dir, 'revert_cls_report.html')

  with open(report_path, 'w') as f:
    f.write(report_html)

  return report_path


if __name__ == '__main__':
  remote_api.EnableRemoteApi(app_id='findit-for-me')
  start_date = datetime(2017, 5, 1)
  end_date = datetime(2017, 5, 16)
  page_size = 100

  suspected_cls_with_reverts = _GetSuspectedCLsWithRevertsWithinDateRange(
      start_date, end_date, page_size)
  categorized_suspected_cls = _CategorizeSuspectedCLs(
      suspected_cls_with_reverts)
  report_html = _GenerateHtmlReport(
      categorized_suspected_cls, start_date, end_date)
  report_path = _WriteReport(report_html)

  print 'Revert CL report availabe at file://%s' % report_path

