import gzip
import threading
import time

from google.cloud import storage

import config


def _upload_to_google_storage(bucket, path, content, content_type, private):
  blob = bucket.blob(path)
  blob.upload_from_string(content)
  blob.metadata = {
      'Rietveld-Private': private and not path.startswith('static/')}
  blob.content_type = content_type
  blob.patch()


class StorageUploadThread:
  def __init__(self):
    client = storage.Client(project=config.storage_project)
    self.bucket = client.get_bucket(config.bucket_name)
    self.start = time.time()
    self.stopped = False
    self.count = 0
    self.count_lock = threading.Lock()
    self.task_queue = []
    self.task_queue_lock = threading.Lock()
    self.workers = [threading.Thread(target=self._target) for _ in range(5)]
    for worker in self.workers:
      worker.start()

  def _target(self):
    while True:
      task = None
      with self.task_queue_lock:
        if len(self.task_queue) and not self.stopped:
          task = self.task_queue.pop()
      if task:
        _upload_to_google_storage(self.bucket, *task)
        with self.count_lock:
          self.count += 1
          if self.count % 100 == 0:
            print('Uploaded %s pages to google storage in %.2fmin' %
                (self.count, (time.time() - self.start) / 60))


  def upload_to_google_storage(self, path, content, content_type, private):
    with self.task_queue_lock:
      content = gzip.compress(content)
      self.task_queue.append((path, content, content_type, private))

  def join(self):
    with self.task_queue_lock:
      self.stopped = True
    for worker in self.workers:
      worker.join()

