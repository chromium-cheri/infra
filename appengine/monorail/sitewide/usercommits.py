# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Cron job that adds all new user commmits to the SQL database daily."""

import json
import logging
import time
from datetime import datetime

import settings
from framework import jsonfeed
from google.appengine.api import urlfetch

class GetCommitsCron(jsonfeed.InternalTask):
  """Fetches commit data from Gitiles and adds it to the CloudSQL database
  """
  def HandleRequest(self, mr):
    repo_url = settings.repo_urls[0]
    if not repo_url.endswith('/'):
      repo_url = repo_url + '/'

    try:
      row_values = []
      most_recent_commit_in_table = self.services.user.usercommits_tbl.Select(
          mr.cnxn,
          cols=['commit_sha'],
          where=[('UserCommits.commit_repo_url = %s', [repo_url])],
          order_by=[('commit_time DESC', [])],
          limit=1)

      if not most_recent_commit_in_table:
        row_values = self.AddCommits(mr.cnxn, repo_url, initializing_repo=True)
      else:
        row_values = self.AddCommits(mr.cnxn, repo_url, updating_repo=True,
            most_recent_commit_in_table=most_recent_commit_in_table)

      self.AddToDatabase(mr.cnxn, row_values)
      self.DropRows(mr.cnxn)

    except urlfetch.Error:
      logging.exception('Caught exception fetching url')

  def AddCommits(self, cnxn, repo_url, initializing_repo=False,
    updating_repo=False, most_recent_commit_in_table=None):
    row_values = []
    adding_new_commits = True
    url = repo_url + '+log/?'
    attempts = 0

    if initializing_repo:
      oldest_commit_in_table = self.services.user.usercommits_tbl.Select(
          cnxn,
          cols=['commit_time'],
          order_by=[('commit_time', [])],
          limit=1)
      empty_table = True
      oldest_commit_in_table_time = 0
      if oldest_commit_in_table:
        empty_table = False
        oldest_commit_in_table_time = oldest_commit_in_table[0][0]
    elif updating_repo:
      last_added_commit = most_recent_commit_in_table[0][0]

    while adding_new_commits and (attempts < 4):
      attempts += 1
      try:
        result = urlfetch.fetch(url + 'format=JSON')
      except (urlfetch.Error) as e:
        logging.warning('GET %s failed: %s', url, e)
        continue

      if result.status_code == 200:
        self.response.write(result.content)
        content = result.content
        try:
          # This line is to strip out the XSSI prefix for Gitiles
          if content.startswith(")]}'"):
            content = content[5:]
          response = json.loads(content)
        except ValueError as e:
          raise Exception('Bad JSON response: %s' % e)

        for commit in response['log']:
          commit_time = datetime.strptime(commit['author']['time'][4:],
              '%b %d %H:%M:%S %Y')
          commit_time = time.mktime(commit_time.timetuple())
          author_id = self.services.user.LookupUserID(
              cnxn, commit['author']['email'], autocreate=True)

          if initializing_repo:
            if ((len(row_values) < settings.usercommits_backfill_max) and
                (empty_table or (commit_time > oldest_commit_in_table_time))):
              row_values.append([commit['commit'],
                  author_id,
                  commit_time,
                  commit['message'],
                  repo_url])
            else:
              adding_new_commits = False
              break
          elif updating_repo:
            if commit['commit'] != last_added_commit:
              row_values.append([commit['commit'],
                  author_id,
                  commit_time,
                  commit['message'],
                  repo_url])
            else:
              adding_new_commits = False
              break

        if 'next' not in response:
          adding_new_commits = False
        if adding_new_commits:
          url = url + 's=' + response['next'] + '&'
          attempts = 0

    return row_values

  def AddToDatabase(self, cnxn, row_values):
    cols = ["commit_sha", "author_id", "commit_time",
      "commit_message", "commit_repo_url"]
    self.services.user.usercommits_tbl.InsertRows(cnxn, cols,
        row_values, ignore=True)

  def DropRows(self, cnxn):
    old_count = self.services.user.usercommits_tbl.SelectValue(cnxn,
        'COUNT(*)')
    if old_count > settings.max_rows_in_usercommits_table:
      order_by = [('commit_time DESC', [])]
      to_delete = self.services.user.usercommits_tbl.Select(cnxn,
          cols=['commit_sha'],
          order_by=order_by,
          offset=settings.max_rows_in_usercommits_table,
          limit=18446744073709551615)
      to_delete = [item[0] for item in to_delete]
      self.services.user.usercommits_tbl.Delete(cnxn,
        commit_sha=to_delete)
