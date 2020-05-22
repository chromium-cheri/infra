import threading
import time


class ThreadPool:
  def __init__(self, pool_name, pool_size, target_fn):
    self.target_fn = target_fn
    self.pool_name = pool_name
    self.pool = []
    self.tasks = []
    self.task_lock = threading.Lock()
    self.count = 0
    self.count_lock = threading.Lock()
    self.start = time.time()
    for _ in range(pool_size):
      t = threading.Thread(target=self._target)
      t.daemon = True
      t.start()

  def _target(self):
    while True:
      task = None
      with self.task_lock:
        if len(self.tasks):
          task = self.tasks.pop()
      if task:
        self.target_fn(*task)
        with self.count_lock:
          self.count += 1
          if self.count % 100 == 0:
            print('%s: Processed %d tasks (at %d tasks/min)' %
                  (self.pool_name,
                   self.count,
                   60 * self.count / (time.time() - self.start)))

  def add_task(self, *args):
    with self.task_lock:
      self.tasks.append(args)
