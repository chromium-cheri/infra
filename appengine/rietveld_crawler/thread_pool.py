import threading
import time

import config


class ThreadPool:
  def __init__(self, process_task_fn, tasks):
    self.process_task_fn = process_task_fn
    self.tasks = tasks
    self.task_lock = threading.Lock()
    self.count = 0
    self.count_lock = threading.Lock()
    self.start = time.time()
    self.pool = []
    for _ in range(config.jobs):
      t = threading.Thread(target=self._worker)
      self.pool.append(t)
      t.daemon = True
      t.start()

  def _worker(self):
    while True:
      with self.task_lock:
        try:
          task = next(self.tasks)
        except StopIteration:
          break
      self.process_task_fn(*task)
      self._print_stats()

  def _print_stats(self):
    with self.count_lock:
      self.count += 1
      if self.count % 100 == 0:
        print(
            '%d tasks processed (at %d tasks/min)' % (
                self.count,
                60 * self.count / (time.time() - self.start)))

  def join(self):
    for t in self.pool:
      t.join()
