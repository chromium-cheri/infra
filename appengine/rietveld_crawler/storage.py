from google.cloud import storage

import config


class _Client:
  def __init__(self):
    self.client = storage.Client(project=config.storage_project)
    self.bucket = self.client.get_bucket(config.bucket_name)

  def upload(self, path, content, content_type, private):
    blob = self.bucket.blob(path)
    blob.upload_from_string(content)
    blob.metadata = {'Rietveld-Private': private}
    blob.content_type = content_type
    blob.patch()

client = _Client()
