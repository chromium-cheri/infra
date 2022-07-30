#!/usr/bin/python3

# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import socket
import json
import sys
import base64
import select
import codecs

codec_map = {
    codecs.BOM_UTF16_LE: 'utf-16-le',
    codecs.BOM_UTF32: 'utf-32',
    codecs.BOM_UTF8: 'utf-8-sig'
}


# Extend argparse action to support dict type args
class ParseDict(argparse.Action):

  def __call__(self, parser, namespace, values, option_string=None):
    setattr(namespace, self.dest, dict())
    for element in values:
      k, v = element.split('=')
      getattr(namespace, self.dest)[k] = v


def send_expr(sock, expr, timeout=60, retries=1):
  """ send_expr sends a given expression to PS and returns the response

  Throws an exception if it exhausts all retry attempts.

  Args:
    sock: socket to send the expression over
    expr: dict representing the powershell expression request
    timeout: timeout in seconds to receive the response
    retries: number of times to retry the expression
  """
  while retries > 0:
    sock.sendall(json.dumps(expr).encode('utf-8'))
    res = resp(sock, timeout=timeout)
    if res:
      return res
    else:
      retries -= 1
  raise Exception('Timeout: {}'.format(expr))


def resp(sock, timeout=60):
  """ resp waits for response on socket. This is bound to be a complete json
  response. So wait until we get a json response and then return it.

  If there is no response after timeout number of seconds. It returns an empty
  response. Note that if the client powershell script is working as intended.
  We should never receive an empty response.

  Args:
    * sock: socket to read response from
    * timeout: time in seconds to wait for the response
  """
  incomplete = True
  data = ''
  response = {}
  # wait to receive any data
  read_sock, _, _ = select.select([sock], [], [], timeout)
  for s in read_sock:
    if s == sock:
      while incomplete:
        # loop until we get a valid json object
        try:
          data += sock.recv(1024).decode('utf-8')
          response = json.loads(data)
          incomplete = False
        except json.JSONDecodeError:
          # might be incomplete json
          incomplete = True
  # ping output is not encoded
  if 'Output' in response and response['Output']:
    # Output is always utf8 encoded
    response['Output'] = decode_logs(response['Output'], 'utf-8')
  if 'Logs' in response and response['Logs']:
    for f, log in response['Logs'].items():
      response['Logs'][f] = decode_logs(log, 'utf-8')
  if 'Error' in response and response['Error']:
    response['Error'] = decode_logs(response['Error'], 'utf-8')

  return response


def handshake(sock, cont=True, retries=100):
  """ handshake performs a check on the powershell to see if we are connected

  Determines if the powershell is up. Sends an expression (int in 0-100 range)
  and waits for the expected output (the given integer). If all retries are
  exhausted, throws an error.

  Args:
    * sock: socket to connect to
    * cont: If true doesn't delete session after executing a handshake
    * retries: Number of times to retry the handshake
  """
  cmd = {'Type': 'PING', 'Cont': cont}
  # check every 10 seconds if the host is up
  res = send_expr(sock, cmd, timeout=10, retries=retries)
  if 'Output' in res and res['Output'] == "PONG":
    return res
  raise Exception('Handshake failed')


def decode_logs(log, encoding):
  log = base64.b64decode(log)
  if not encoding:
    # Some logs may be encoded differently. Check if they have the unicode
    # BOM at the start and decode them.
    for k, v in codec_map.items():
      if len(log) >= len(k) and k == log[:len(k)]:
        # See codec_map for codec to decode string mapping
        return log.decode(v)
  else:
    return log.decode(encoding)


def main():
  desc = ''' Invoke an expression on the host machine.
         '''

  parser = argparse.ArgumentParser(description=desc)
  parser.add_argument(
      '-s',
      '--sock',
      metavar='host:port',
      type=str,
      help='ipv4 host and port',
      required=True)
  parser.add_argument(
      '-e',
      '--expr',
      metavar='expression',
      type=str,
      help='expression to execute')
  parser.add_argument(
      '-t',
      '--timeout',
      metavar='60',
      type=int,
      help='timeout in seconds',
      default=60)
  parser.add_argument(
      '-c',
      '--cont',
      action='store_true',
      default=False,
      help='continue the powershell session')
  parser.add_argument(
      '-l',
      '--let',
      action=ParseDict,
      nargs="*",
      metavar="foo=bar",
      help='Use the given context')
  parser.add_argument(
      '-d',
      '--debug',
      action='store_true',
      default=False,
      help='Drop a powershell prompt after executing command')
  parser.add_argument(
      '-L',
      '--log',
      metavar='C:\Windows\System32\Logs\Install.log',
      action="append",
      type=str)

  args = parser.parse_args()

  if not args.debug and not args.expr:
    raise Exception('Nothing to do. No expression or debug flag given')

  sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
  host, port = args.sock.split(':')
  sock.connect((host, int(port)))

  res = handshake(sock, cont=True)

  # add given context to the session
  if args.let:
    for k, v in args.let.items():
      cmd = {'Type': 'Expr', 'Expr': '${} = {}'.format(k, v), 'Cont': True}
      response = send_expr(sock, cmd, timeout=args.timeout)

  if args.expr:
    cmd = {
        'Type': 'Expr',
        'Expr': args.expr,
        'Logs': args.log,
        'Cont': args.cont or args.debug
    }  # continue session if we are debugging
    response = send_expr(sock, cmd, timeout=args.timeout)
    json.dump(response, sys.stdout)

  if args.debug:
    while True:
      cmd = {
          'Type': 'Expr',
          'Expr': input('PS {}>'.format(res['PWD'])),
          'Cont': True
      },
      res = send_expr(sock, cmd, timeout=args.timeout)
      if 'Output' in res and res['Output']:
        print(res['Output'])
      if 'Error' in res and res['Error']:
        print(res['Error'])

  sock.close()


main()
