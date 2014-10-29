#!/usr/bin/env python

from __future__ import print_function

import argparse
import contextlib
import json
import os
import platform
import socket
import struct
import sys
import threading
import time

BUTLER_MAGIC = 'BTLR1\x1E'

config = {
    'name': 'MyName',
    'undefined': {'a': 1},
    'Content-Type': 'text/plain; charset=UTF-8',
    'tee': 'stdout',
}

def uvarint_encode(value):
  data = []
  while value >= 0x80:
    data.append((value & 0xFF) | 0x80)
    value >>= 7
  data.append(value)
  return ''.join(chr(x) for x in data)

class StreamEmitter(object):
  def __init__(self, path, delay):
    self.path = path
    self.delay = (delay / 1000.0)

  @contextlib.contextmanager
  def open(self):
    fd = None
    try:
      if platform.system() == 'Windows':
        # Windows (Named Pipes, e.g., \\.\pipe\butler)
        fd = open(self.path, 'w')
        def writefunc(data):
          fd.write(data)
          fd.flush()
      else:
        # UNIX domain socket (e.g., /a/b/butler.sock)
        fd = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        fd.connect(self.path)
        def writefunc(data):
          fd.send(data)
      yield writefunc
    finally:
      if fd:
        fd.close()

  def transaction(self):
    with self.open() as w:
      data = json.dumps(config)
      size = uvarint_encode(len(data))

      print('Writing header', file=sys.stderr)
      w(BUTLER_MAGIC + size + data)

      for i in xrange(10):
        print('Writing line', i, file=sys.stderr)
        w('HERE IS LINE %d\n' % (i,))
        time.sleep(self.delay)

def serve_multi(emitter, nthreads):
  threads = []
  for i in xrange(nthreads):
    thread = threading.Thread(
        name="Sender %d" % (i,),
        target=emitter.transaction,
    )
    threads.append(thread)
    thread.start()

  for th in threads:
    th.join()

def main():
  parser = argparse.ArgumentParser()
  parser.add_argument('path',
      help="The path to the Butler stream server socket")
  parser.add_argument('-t', '--threads', type=int, default=1,
      help="The number of simultaneous threads to run")
  parser.add_argument('-d', '--delay', type=int, default=1000,
      help="The delay (in milliseconds) in between messages")
  args = parser.parse_args()

  path = os.path.expanduser(args.path)
  if not os.path.exists(path):
    raise ValueError("Specified Butler socket path does not exist: %s" % (
        path,))
  emitter = StreamEmitter(path, args.delay)

  if args.threads > 1:
    serve_multi(emitter, args.threads)
  else:
    emitter.transaction()
  return 0

if __name__ == '__main__':
  sys.exit(main())
