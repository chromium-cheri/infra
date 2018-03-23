#!/usr/bin/env python
# Copyright 2013 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

"""A test python api to query ios-device-check tasks on swarming bots

Use tool of swarming.py
https://chromium.googlesource.com/external/github.com/luci/luci-py/+/master/client/swarming.py

Command to query task data of a specific date using this tool:
  `python analyze_ios_task.py -d 20180317`
The result will be exported to csv file 'task_data_YYYY-MM-DD.csv'.
"""

import os
import csv
import datetime
import json
import logging
import argparse
import subprocess
import sys

_SWARMING_PY_PATH = os.path.join(os.path.dirname(__file__), 'luci',
                                 'client', 'swarming.py')

def AnalyzeTaskData(args):
  start_time = datetime.datetime.combine(
      args.date, datetime.time(00, 00, 00)).strftime('%s')
  end_time = datetime.datetime.combine(
      args.date, datetime.time(23, 59, 59)).strftime('%s')

  query_task_cmd = [
      'python',
      _SWARMING_PY_PATH,
      'query',
      '-S', 'https://touch-swarming.appspot.com',
      'tasks/list?tags=name:ios-device-check&' +
      'tags=pool:Chrome&state=COMPLETED_FAILURE&' +
      'end=%s&limit=1000&start=%s' % (end_time, start_time)
  ]
  # subprocess.check_call(query_task_cmd)
  process = subprocess.Popen(query_task_cmd, stdout=subprocess.PIPE)
  out, _ = process.communicate()
  data = json.loads(out)
  bot_list = []
  for item in data['items']:
    if 'bot_id' in item:
      bot_list.append(item['bot_id'])
  bot_count_dict = dict((bot, bot_list.count(bot)) for bot in bot_list)

  csv_file = 'task_data_%s.csv' % args.date.date()
  with open(csv_file, 'wb') as csv_file:
    writer = csv.writer(csv_file)
    for key in sorted(bot_count_dict):
       writer.writerow([key, bot_count_dict[key]])
    writer.writerow([])
    writer.writerow(['total_bot_number', len(bot_count_dict)])
    writer.writerow(['total_task_number', sum(bot_count_dict.values())])
    writer.writerow(['average_task_per_bot',
                     sum(bot_count_dict.values()) / len(bot_count_dict)])
    writer.writerow(['max_task_per_bot', max(bot_count_dict.values())])


def main():
  parser = argparse.ArgumentParser(
  	description='A script to analyze ios-device-check task data via swarming.py')

  parser.add_argument('-d', '--date', required=True,
  	                  type=lambda d: datetime.datetime.strptime(d, '%Y%m%d'),
                      help="The query date, with format YYYYMMDD", )

  args = parser.parse_args()
  AnalyzeTaskData(args)


if __name__ == '__main__':
  sys.exit(main())

