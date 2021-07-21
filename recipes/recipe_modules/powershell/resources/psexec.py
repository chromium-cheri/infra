# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import subprocess
import argparse
import sys
import os
import re
import json
import codecs

ALLOWLIST = [
    re.compile(y) for y in [
        '^.*\.log$',  # Log files
    ]
]

# TODO(anushruth): Update list with all other possibilities.
codec_map = {
    codecs.BOM_UTF16_LE: 'utf-16-le',
    codecs.BOM_UTF32: 'utf-32',
    codecs.BOM_UTF8: 'utf-8-sig'
}


def main(argv):
  """Runs the given powershell command and writes all the logs to stdout """
  parser = argparse.ArgumentParser(
      description="""Runs a powershell command,
                     waits for its completion and returns all
                     the output logs to stdout as a json""",
      epilog="""Meant to be used by the powershell
                recipe module to run a command that
                generates multiple logs and stream the logs
                back to the recipe""")

  # command is the actual powershell command required to be run
  parser.add_argument(
      '--command',
      action='store',
      required=True,
      help='powershell command to execute')
  parser.add_argument(
      '--logs',
      action='store',
      required=False,
      nargs='*',
      help='log file or dir to watch and return stuff from')
  parser.add_argument(
      'args',
      action='store',
      nargs='*',
      help='optionals args to the powershell command')

  iput = parser.parse_args(argv[1:])
  logs = exec_ps(iput.command, iput.args, iput.logs)
  print(json.dumps(logs))


def ensure_logs(logs):
  if logs:
    for log in logs:
      if not os.path.exists(log) and not is_allowed(log):
        # If the path doesn't exist and is not a file. Create the dir
        os.makedirs(log)


def exec_ps(command, args, logs):
  """ Executes a power shell command and waits for it to complete.
      Returns all the logs on completion as a json to stdout.      """
  ensure_logs(logs)
  psc = [command]
  if args:
    psc += args
  # append the command and args and pass it to powershell
  psc = ['powershell', '-Command'] + psc
  l = {}
  try:
    output = subprocess.check_output(psc, stderr=subprocess.STDOUT)

    try:
      # Check if the out put is a json file
      jout = json.loads(output)
    except Exception as j:
      # not a json return script
      l['stdout_stderr'] = output
      # It's not known if the script completed successfully
      l['res'] = {
          'Success': True,
          'ErrorInfo': {
              'Message':
                  'No json object returned. Check stdout_stderr for results. {}'
                  .format(j),
          }
      }
    else:
      # It's a json file
      l['res'] = jout

  except subprocess.CalledProcessError as e:
    # Non zero return by the script/cmd run
    l = {
        'res': {
            'Success': False,
            'Command': e.cmd,
            'ErrorInfo': {
                'Message': e.output,
            },
        },
        'stdout_stderr': e.output,
    }

  finally:
    # Read all the logs to stdout
    if logs:
      for log in logs:
        if os.path.isdir(log):
          for k, v in read_logs([os.path.join(log, x) for x in os.listdir(log)
                                ]).items():
            l[k] = v
        else:
          op = read_logs(log, l)
          l[log] = op[log]

  return l


def read_logs(logs):
  """ Reads all the given files to RAM and returns a dict of contents """
  l = {}
  for log in logs:
    if not os.path.isdir(log) and is_allowed(log):
      f = open(log, 'r')
      contents = f.read()
      l[log] = contents
      # Some logs may be encoded differently. Check if they have the unicode
      # BOM at the start and decode them. ADKSetup is known to generate logs
      # with different encodings during the same run.
      for k, v in codec_map.items():
        if len(contents) >= len(k) and k == contents[:len(k)]:
          # See codec_map for codec to decode string mapping
          l[log] = contents.decode(v)
          break
      f.close()
  return l


def is_allowed(l):
  """ Implements ALLOWLIST """
  for d in ALLOWLIST:
    if d.match(l) != None:
      return True
  return False


if __name__ == '__main__':
  main(sys.argv)
