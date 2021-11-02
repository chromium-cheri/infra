#!/usr/bin/env python3
# Copyright (c) 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""A webserver for devtools frontend assets."""

import gzip
import io
import mimetypes
import os
import string
from typing import Optional
import zipfile
import logging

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
  storage_client = storage.Client()
  local_bucket = storage_client.get_bucket(LOCAL_BUCKET_NAME)
  remote_bucket = storage_client.get_bucket(REMOTE_BUCKET_NAME)

_version_by_revision = dict()


# Custom flask server to execute startup checks before serving files
class StartupCheckFlask(flask.Flask):

  def run(self, *args, **kwargs):
    startup_checks.run()
    return super().run(*args, **kwargs)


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
    logging.warn(
        'Requested file %s for version %s, but devtools-frontend.zip does not '
        'exist', filename, version)
    return None

  # Extract requested file
  content = blob.download_as_bytes()
  with io.BytesIO(content) as zip_bytes, zipfile.ZipFile(zip_bytes) as zip_file:
    base_dir = (
        "devtools-frontend/gen/third_party/devtools-frontend/src/front_end/")
    path = f"{base_dir}{filename}"

    # We do not sanitize the path, since the zipfile library validates the
    # existence of the path by looking up the exact string in the archive's
    # table of contents.
    try:
      return zip_file.read(path)
    except KeyError:  # If the requested file does not exist
      logging.info(
          'Requested file %s for version %s, but file does not '
          'exist in devtools-frontend.zip', filename, version)
      return None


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
  # Validate revision format
  hexdigits = set(string.hexdigits.lower())
  if len(revision) != 40 or not all(d in hexdigits for d in revision):
    logging.info('Invalid revision format %s', revision)
    return None

  # Try to get revision from cache
  version = _version_by_revision.get(revision)

  # Otherwise, retrieve version from chromium dash
  if not version:
    response = requests.get(CHROMIUM_DASH_URL + revision).json()
    if "error" in response:
      assert response["error"] == "Commit not found.", (
          f"Unhandled response `{response['error']}` received from "
          f"chromiumdash")
      logging.info('Revision %s is not included in a version (yet)', revision)
      return None

    version = response.get("earliest")
    assert len(version.split(".")) == 4, (
        f"Chromiumdash returned version {version}, bur 4 parts expected.")

    # Cache version
    _version_by_revision[revision] = version

  return version


def get_content_type(filename: str) -> str:
  return mimetypes.guess_type(filename)[0] or "text/plain"


# If `entrypoint` is not defined in app.yaml, App Engine will look for an app
# called `app` in `main.py`.
app = StartupCheckFlask(__name__)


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
  if not version:  # Invalid revision
    return flask.abort(404)

  content = retrieve_file_from_local_storage(version, filename)
  if not content:  # Version artifact or file not available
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


if __name__ == "__main__":
  # This is used when running locally only. When deploying to Google App
  # Engine, a webserver process such as Gunicorn will serve the app. You
  # can configure startup instructions by adding `entrypoint` to app.yaml.
  app.run(host="0.0.0.0", port=8080, debug=True)
