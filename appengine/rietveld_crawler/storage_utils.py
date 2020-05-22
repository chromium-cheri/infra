from google.cloud import storage

import config


_CLIENT = storage.Client(project=config.storage_project)
_BUCKET = _CLIENT.get_bucket(config.bucket_name)


def upload_to_google_storage(path, content, content_type, private):
  blob = _BUCKET.blob(path)
  blob.upload_from_string(content)
  blob.metadata = {
      'Rietveld-Private': private and not path.startswith('static/')}
  blob.content_type = content_type
  blob.patch()
