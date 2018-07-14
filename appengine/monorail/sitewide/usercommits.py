# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Cron job that adds all new user commmits to the SQL database daily."""

import json
import logging
from framework import jsonfeed
from datetime import datetime
from services import user_svc
import time
from google.appengine.api import urlfetch
import webapp2

class GetCommitsCron(jsonfeed.InternalTask):
  """Fetches commit data from Gitiles and adds it to the CloudSQL database
  """
  def HandleRequest(self, mr):
    usercommits_max = 20000
    #Number of commits to add from a new repo if there's no oldest commit or
    #less than 20k commits in the database
    backfill_max = 10000
    repo_url = 'https://chromium.googlesource.com/infra/infra/'
    try:
      row_values = []
      adding_new_commits = True
      url = repo_url + '+log/?'

      most_recent_commit_in_repo = self.services.user.usercommits_tbl.Select(
          mr.cnxn,
          cols=['commit_sha'],
          where=[('UserCommits.commit_repo = %s', [repo_url])],
          order_by=[('commit_time', [])],
          limit=1)

      if len(most_recent_commit_in_repo) == 0:
        oldest_commit_in_table = self.services.user.usercommits_tbl.Select(
            mr.cnxn,
            cols=['commit_time'],
            order_by=[('commit_time', [])],
            limit=1)
        empty_table = True
        oldest_commit_in_table_time = 0
        if len(oldest_commit_in_table) != 0:
          empty_table = False
          oldest_commit_in_table_time = oldest_commit_in_table[0][0]

        while adding_new_commits:
          result = urlfetch.fetch(url + 'format=JSON')
          if result.status_code == 200:
            self.response.write(result.content)
            content = result.content
            content = content[5:]
            response = json.loads(content)
            for commit in response['log']:
              commit_time = datetime.strptime(commit['author']['time'][4:],
                  '%b %d %H:%M:%S %Y')
              commit_time = time.mktime(commit_time.timetuple())
              if ((len(row_values) < backfill_max) and (empty_table or
                  (commit_time > oldest_commit_in_table_time))):
                author_id = self.services.user.LookupUserID(
                    mr.cnxn, commit['author']['email'], autocreate=True)
                row_values.append([commit['commit'],
                    author_id,
                    commit_time,
                    commit['message'],
                    repo_url])
              else:
                adding_new_commits = False
                break
              if adding_new_commits:
                url = url + 's=' + response['next'] + '&'
      else:
        last_added_commit = most_recent_commit_in_repo[0][0]
        while adding_new_commits:
          result = urlfetch.fetch(url + 'format=JSON')
          if result.status_code == 200:
            self.response.write(result.content)
            content = result.content
            if content.startswith(")]}'\n"):
              content = content[5:]
            response = json.loads(content)

            for commit in response['log']:
              if commit['commit'] != last_added_commit:
                author_id = self.services.user.LookupUserID(
                    mr.cnxn, commit['author']['email'], autocreate=True)
                commit_time = datetime.strptime(commit['author']['time'][4:],
                    '%b %d %H:%M:%S %Y')
                commit_time = time.mktime(commit_time.timetuple())
                row_values.append([commit['commit'],
                    author_id,
                    commit_time,
                    commit['message'],
                    repo_url])
              else:
                adding_new_commits = False
                break
            if adding_new_commits:
              url = url + 's=' + response['next'] + '&'

      #Add to database
      cols = ["commit_sha", "author_id", "commit_time",
        "commit_message", "commit_repo"]
      self.services.user.usercommits_tbl.InsertRows(mr.cnxn, cols,
          row_values, ignore=True)

      #Drop rows over table limit
      old_count = self.services.user.usercommits_tbl.SelectValue(mr.cnxn,
          'COUNT(*)')
      if old_count > usercommits_max:
        order_by = [('commit_time DESC', [])]
        to_delete = self.services.user.usercommits_tbl.Select(mr.cnxn,
            cols=['commit_sha'],
            order_by=order_by,
            offset=usercommits_max,
            limit=18446744073709551615)
        to_delete = [item[0] for item in to_delete]
        self.services.user.usercommits_tbl.Delete(mr.cnxn,
          commit_sha=to_delete)

    except urlfetch.Error:
        logging.exception('Caught exception fetching url')
