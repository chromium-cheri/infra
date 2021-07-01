# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style liense that can be
# found in the LICENSE file.

"""Some utilities for concurrency."""

import multiprocessing
import sys
import threading
import time
import traceback
import util

from collections import deque

class Pool():
  class Thread(threading.Thread):
    def __init__(self, target, args, event, errors):
      super(Pool.Thread, self).__init__()

      self.target = target
      self.args = args
      self.event = event
      self.errors = errors

    def run(self):
      try:
        self.target(*self.args)
      except:
        self.errors.append(''.join(traceback.format_exception(*sys.exc_info())))

      self.event.set()

  class TaskException(Exception):
    pass

  def __init__(self, cpus=None):
    self.queued_threads = deque()
    self.active_threads = []
    self.target_active_thread_count = cpus or multiprocessing.cpu_count()
    self.errors = []
    self.event = threading.Event()

  def apply(self, f, args):
    self.queued_threads.appendleft(Pool.Thread(f, args, self.event, self.errors))

  def run_all(self):
    while self.queued_threads or self.active_threads:
      if self.errors:
        error = self.errors[0]
        util.LOGGER.error('Build task failed, exiting')
        raise Pool.TaskException(error)

      self.active_threads = [t for t in self.active_threads if t.is_alive()]
      new_threads_to_run = min(
          len(self.queued_threads),
          self.target_active_thread_count - len(self.active_threads))
      if new_threads_to_run > 0:
        for _ in range(new_threads_to_run):
          t = self.queued_threads.pop()
          t.start()
          self.active_threads.append(t)

      self.event.wait(1) # second
      self.event.clear()

class KeyedLock():
  def __init__(self):
    self.lock = threading.Lock()
    self.lock_dict = {}

  def get(self, key):
    self.lock.acquire()
    lock = self.lock_dict.get(key)
    if not lock:
      self.lock_dict[key] = lock = threading.Lock()
    self.lock.release()

    return lock
