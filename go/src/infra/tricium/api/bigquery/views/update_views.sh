#!/bin/bash
# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Usage: update_views.sh appid
# Requirements: You must first install bq.

set -eu

if ! (command -v bq) > /dev/null; then
  echo "Please install 'bq' from gcloud SDK"
  echo "  https://cloud.google.com/sdk/install"
  exit 1
fi

if [ $# -eq 0 ]; then
  echo "Usage: update_views.sh appid"
  exit 1
fi
APPID="$1"

function update_view {
  viewname="$1"
  description="$2"
  query=$(sed "s/tricium-prod/${APPID}/" < "$viewname.sql")
  echo "Updating ${viewname}..."
  bq rm -f "${APPID}:${viewname}"
  if ! (bq mk --project_id "$APPID" \
      --use_legacy_sql=false \
      --description="$description" \
      --view="$query" "$viewname" ); then
    echo "Failed to update ${viewname}"
    exit 1
  fi
}

echo "Updating BigQuery views..."
# The order of this list is important because some views depend on other
# views, and update will fail if the depended-on views aren't yet there.
update_view analyzer.total_comments "Counts of total comments per analyzer"
update_view analyzer.last_comments "Counts of final comments per analyzer"
update_view analyzer.efficacy "Proportion of comments fixed per analyzer"
update_view analyzer.change_comment_ids "Comments with change and comment IDs"
update_view analyzer.comment_latency "Time between analyze request and post"
update_view events.analyzer_event_type "Events with change and analyzer info"
update_view events.not_useful_changes "Not useful events with change info"
update_view events.comments_not_useful "Comments that were marked as not useful"
update_view events.analyzer_not_useful_proportion \
  "Proportion of comments marked not useful by analyzer by day"
update_view events.category_not_useful_proportion \
  "Proportion of comments marked not useful by category by day"
