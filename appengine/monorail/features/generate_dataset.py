"""This module is used to go from raw data to a csv dataset to build models for
   component prediction.
"""
import argparse
import string
import sys
print(sys.path)
import MySQLdb as mdb
import csv
import re
import logging
import time
import os
from framework import sql

def build_component_dataset(csv_file):
  """Main function to build dataset for training models.

  Args:
    data_path: The file path to store the dataset.
  """

  logging.error("Building dataset!!")
  con = sql.MonorailConnection()

  csv_writer = csv.writer(csv_file, delimiter=',', quotechar='"')

  logging.info("Downloading the dataset from database.")

  issue_table = sql.SQLTableManager('Issue')
  closed_index = sql.SQLTableManager('ComponentIssueClosedIndex')

  close = closed_index.SelectValue(con, col='closed_index')

  closed_index.Update(con, delta={'closed_index' : 10})
  last_close = issue_table.Select(con,
                                  cols=['closed'],
                                  where=[('closed > %s', [str(close)])],
                                  order_by=[('closed DESC', [])],
                                  limit=100)[0][0]

  issues = issue_table \
            .Select(con,
                     cols=
                     ['GROUP_CONCAT(ComponentDef.id SEPARATOR \',\')',
                      'GROUP_CONCAT(CommentContent.content SEPARATOR \' \')'],
                     joins=[('Issue2Component ON Issue2Component.issue_id '
                             + '= Issue.id', []),
                            ('ComponentDef ON ComponentDef.id '
                             + '= Issue2Component.component_id', []),
                            ('Comment ON Comment.issue_id = Issue.id', []),
                            ('CommentContent ON CommentContent.id '
                             + '= Comment.commentcontent_id', [])],
                    where=[('Issue.closed > %s', [str(close)]),
                           ('Issue.closed <= %s', [str(last_close)]),
                           ('Issue.project_id = %s', [str(16)])],
                     group_by=['Issue.id'])


  # For each issue, get component ids and concatenated issue comment content
 # ("""SELECT GROUP_CONCAT(ComponentDef.id SEPARATOR ',') AS ComponentIds,
  #           GROUP_CONCAT(CommentContent.content SEPARATOR ' ') AS Comments
   #          FROM Issue2Component, Issue, ComponentDef, Comment, CommentContent
    #         WHERE Issue2Component.issue_id = Issue.id
     #        AND ComponentDef.id = Issue2Component.component_id
      #       AND Comment.issue_id = Issue.id
       #      AND Comment.commentcontent_id = CommentContent.id
        #     AND Issue.closed > """  + str(close)
#   + """ AND Issue.closed <= """ + str(last_close)
 #            + """ AND Issue.project_id = 16
  #           GROUP BY Issue.id
   #          ORDER BY Issue.closed
    #         """)

  logging.info("Query tried")
#  results = connection.use_result()

 # issue = results.fetch_row()

  for issue in issues:
    pretty_issue = issue[0][1].lower().strip()
    no_punctuation_issue = re.sub('[^\w\s]|_+', '', pretty_issue)
    one_space_issue = " ".join(no_punctuation_issue.split())
    final_issue = issue[0][0], one_space_issue
    csv_writer.writerow(final_issue)
#    issue = results.fetch_row()

  closed_index.Update(con, delta={'closed_index' : last_close})

  return csv_file

if __name__ == "__main__":
 # parser = argparse.ArgumentParser()

  #parser.add_argument("host")
 # parser.add_argument("user")
 # parser.add_argument("password")
 # parser.add_argument("data_path")
  #args = parser.parse_args()

  f = open('dataset.csv', 'w')
  build_component_dataset(f)
