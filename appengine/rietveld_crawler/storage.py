import asyncio
import concurrent.futures

from google.cloud import storage

import config


class _Client:
  def __init__(self):
    self.client = storage.Client(project=config.storage_project)
    self.bucket = self.client.get_bucket(config.bucket_name)
    self.executor = concurrent.futures.ThreadPoolExecutor(max_workers=8)

  def _upload(self, path, content, content_type, private):
    blob = self.bucket.blob(path)
    blob.upload_from_string(content)
    blob.metadata = {'Rietveld-Private': private}
    blob.content_type = content_type
    blob.patch()

  async def upload(self, path, content, content_type, private):
    loop = asyncio.get_event_loop()
    await loop.run_in_executor(
        self.executor, self._upload, path, content, content_type, private)

client = _Client()
