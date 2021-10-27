# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""A webserver for devtools frontend assets."""

import gzip
import io
import os
from typing import Optional
import zipfile

from config import (
    REMOTE_BUCKET_NAME,
    REMOTE_BUCKET_PATH,
    LOCAL_BUCKET_NAME,
    CHROMIUM_DASH_URL,
)
import flask
from google.cloud import storage
import requests
import startup_checks


# Access to cloud resources is only available within GAE
if os.getenv("IS_CLOUD"):
  startup_checks.run()
  
  storage_client = storage.Client()
  local_bucket = storage_client.get_bucket(LOCAL_BUCKET_NAME)
  remote_bucket = storage_client.get_bucket(REMOTE_BUCKET_NAME)


_version_by_revision = dict()


CONTENT_TYPES = {
    ".html": "text/html",
    ".jpg": "image/jpeg",
    ".gif": "image/gif",
    ".png": "image/png",
    ".js": "application/x-javascript",
    ".svg": "image/svg+xml",
    ".css": "text/css",
    ".manifest": "text/cache-manifest",
    ".zip": "application/zip",
}


def get_local_path(version: str, filename: str) -> str:
  """Return the storage path for a given file within the local bucket."""
  return f"{version}/{filename}"


def retrieve_file_from_local_storage(version: str,
                                     filename: str) -> Optional[str]:
  """Return a devtools frontend file for a given chrome version.

  Args:
    version (str): Chrome version <major.minor.build.patch>
    filename (str): Path to required file

  Returns:
    Optional[str]: File content or None if file does not exist
  """

  # Retrieve blob content
  path = get_local_path(version, filename)
  blob = local_bucket.get_blob(path)

  if not blob:
    return None

  return blob.download_as_bytes().decode("utf-8")


def save_content_to_local_storage(version: str, filename: str,
                                  content: str) -> None:
  # Upload to new blob
  path = get_local_path(version, filename)
  blob = local_bucket.blob(path)
  blob.upload_from_string(content)


def retrieve_file_from_zip(version: str, filename: str) -> Optional[str]:
  # Retrieve zip archive
  blob = remote_bucket.get_blob(REMOTE_BUCKET_PATH % version)
  if not blob:
    # TODO(alexschulze) We should ensure that there is a zip file for each
    # version we are requesting, so there should be some log here that the
    # zip file was not found.
    return None

  # Extract requested file
  content = blob.download_as_bytes()
  with io.BytesIO(content) as zip_bytes, zipfile.ZipFile(zip_bytes) as zip_file:
    base_dir = (
        "devtools-frontend/gen/third_party/devtools-frontend/src/front_end/")
    path = f"{base_dir}{filename}"

    if path not in zip_file.namelist():
      return None

    return zip_file.read(path)


def process_response(response: flask.Response) -> flask.Response:
  # Gzip the response if supported by the client
  encodings = flask.request.headers.get("accept-encoding")
  if encodings and "gzip" in encodings.replace(" ", "").split(","):
    new_data = gzip.compress(response.data)
    response.set_data(new_data)
    response.headers["Content-Encoding"] = "gzip"

  return response


def get_version_from_revision(revision: str) -> Optional[str]:
  """Return the earliest chrome version where the revision is included.

  The data is pulled from the chromiumdash project (part of infra_internal),
  and cached in-memory.

  Args:
    revision (str): 40 character chromium revision

  Returns:
    Optional[str]: Version or None if commit is invalid or not included in a
                   version.
  """

  # Try to get revision from cache
  version = _version_by_revision.get(revision)

  # Otherwise, retrieve version from chromium dash
  if not version:
    response = requests.get(CHROMIUM_DASH_URL + revision).json()
    if "error" in response:
      assert response["error"] == "Commit not found.", (
          f"Unhandled response `{response['error']}` received from "
          f"chromiumdash")
      return None

    version = response.get("earliest")

    # Cache version
    _version_by_revision[revision] = version

  return version


def get_content_type(filename: str) -> str:
  extension = os.path.splitext(filename)[1]
  return CONTENT_TYPES.get(extension, "text/plain")


# If `entrypoint` is not defined in app.yaml, App Engine will look for an app
# called `app` in `main.py`.
app = flask.Flask(__name__)


@app.route("/")
def index():
  return ""


@app.route("/serve_rev/@<string:revision>/<path:filename>")
def serve_rev(revision: str, filename: str) -> flask.Response:
  """Return the devtools frontend file for a given revision.

  Returns:
    200: Existing revision, remote archive and file.
    404: Invalid or non-existing revisions.
    404: Non-existing files within the zip-archive.
    500: Unhandled code exceptions.
  """
  version = get_version_from_revision(revision)

  if not version:
    return flask.abort(404)

  content = retrieve_file_from_local_storage(version, filename)
  if not content:
    content = retrieve_file_from_zip(version, filename)
    if not content:
      return flask.abort(404)

    save_content_to_local_storage(version, filename, content)

  response = flask.Response(content)
  response.headers["Content-Type"] = get_content_type(filename)
  return process_response(response)


@app.route("/serve_file/@<string:revision>/<path:filename>")
def serve_file(revision: str, filename: str) -> flask.Response:
  # We keep this endpoint for legacy reasons
  return serve_rev(revision, filename)


# if __name__ == "__main__":
#   # This is used when running locally only. When deploying to Google App
#   # Engine, a webserver process such as Gunicorn will serve the app. You
#   # can configure startup instructions by adding `entrypoint` to app.yaml.
#   startup_checks.run()
#   app.run(host="0.0.0.0", port=8080, debug=True)
