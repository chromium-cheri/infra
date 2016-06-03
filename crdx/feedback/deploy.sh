#!/bin/bash

set -ex

gzip -k feedback.js
gsutil -h "Content-Encoding:gzip" \
       -h "Content-Type:application/javascript; charset=utf-8" \
       cp feedback.js.gz gs://crdx-feedback.appspot.com/feedback.js
rm feedback.js.gz
gsutil acl ch -u AllUsers:R gs://crdx-feedback.appspot.com/feedback.js
