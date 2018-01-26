"""This module is used to go from raw data to a csv dataset to build models for
   component prediction.
"""
import argparse
import string
import sys
import MySQLdb as mdb
import csv
import re
import logging
import random
import time
import os
import settings
from framework import sql
from framework import servlet

ISSUE_LIMIT = 5000
ISSUES_PER_RUN = 50

def build_component_dataset(issue, csv_file):
  """Main function to build dataset for training models.

  Args:
    data_path: The file path to store the dataset.
  """

  logging.info("Building dataset")
  con = sql.MonorailConnection()

  csv_writer = csv.writer(csv_file, delimiter=',', quotechar='"')

  logging.info("Downloading the dataset from database.")

  issue_table = sql.SQLTableManager('Issue')
  component_table = sql.SQLTableManager('Issue2Component')
  closed_index = sql.SQLTableManager('ComponentIssueClosedIndex')

  close = closed_index.SelectValue(con, col='closed_index')

  last_close = issue_table.Select(con,
                                  cols=['closed'],
                                  where=[('closed > %s', [str(close)]),
                                         ('project_id = %s', [str(16)])],
                                  order_by=[('closed', [])],
                                  limit=ISSUE_LIMIT)[ISSUE_LIMIT - 1][0]

  issues = issue_table.Select(con,
                              cols=['id'],
                              where=[('closed > %s', [str(close)]),
                                     ('closed <= %s', [str(last_close)]),
                                     ('project_id = %s', [str(16)])])


  logging.info("Close: " + str(close))
  logging.info("Last close: " + str(last_close))

  # Get the comments nad components for 50 issues at a time so as to not
  # overwhelm a single shard with all 5000 issues at once
  for i in range(0, len(issues), ISSUES_PER_RUN):
    issue_list = [str(x[0]) for x in issues[i:i+ISSUES_PER_RUN]]

    comments = issue.GetCommentsForIssues(con, issue_list, content_only=True)

    shard_id = random.randint(0, settings.num_logical_shards - 1)

    components = component_table.Select(con,
                                        cols=['issue_id',
                                              'GROUP_CONCAT(component_id '
                                              + 'SEPARATOR \',\')'],
                                        group_by=['issue_id'],
                                        shard_id=shard_id,
                                        issue_id=issue_list)

    for component in components:
      comment_string = " ".join(
          [comment.content for comment in comments[component[0]]])

      pretty_issue = comment_string.lower().strip()

      no_punctuation_issue = re.sub('[^\w\s]|_+', '', pretty_issue)
      one_space_issue = " ".join(no_punctuation_issue.split())

      final_issue = component[1], one_space_issue
      csv_writer.writerow(final_issue)

  closed_index.Update(con, delta={'closed_index' : last_close})

  return csv_file
