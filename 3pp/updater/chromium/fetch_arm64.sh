#!/bin/bash
set -e
if [ $# -ne 1 ]; then
  echo "Unsupported number of arguments: got $# (expected 1)"
  exit 1
fi

if [ $1 == "latest" ]; then
  curl -sL 'https://storage.googleapis.com/storage/v1/b/chromium-browser-snapshots/o/Mac_Arm%2FLAST_CHANGE?alt=media'
  echo
  exit
fi

if [ $1 == "get_url" ]; then
  echo '{'
  echo "  \"url\": [\"https://storage.googleapis.com/storage/v1/b/chromium-browser-snapshots/o/Mac_Arm%2F${_3PP_VERSION}%2Fupdater.zip?alt=media\"],"
  echo '  "ext": ".zip",'
  echo '  "name": ["updater.zip"]'
  echo '}'
  exit
fi

echo "Unsupported argument: $1"
exit 2
