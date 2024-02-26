#!/bin/sh
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Reference: http://google3/third_party/luci_py/latest/appengine/swarming/setup_bigquery.sh

set -eu

cd "$(dirname $0)"

if ! (which bq) > /dev/null; then
  echo "Please install 'bq' from gcloud SDK"
  echo "  https://cloud.google.com/sdk/install"
  exit 1
fi

if [ $# != 1 ]; then
  echo "usage: setup_bigquery_views.sh <instanceid>"
  echo ""
  echo "Pass one argument which is the instance name"
  exit 1
fi

APPID=$1

echo "- Make sure the BigQuery API is enabled for the project:"
# It is enabled by default for new projects, but it wasn't for older projects.
gcloud services enable --project "${APPID}" bigquery-json.googleapis.com

# Permission is grantes via overground, skipping here

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest chrome_platforms_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.chrome_platforms_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    FROM `'"${APPID}"'`.ufs.chrome_platforms_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.chrome_platforms_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.chrome_platforms_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest vlans_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.vlans_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.vlans_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.vlans_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.vlans_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest machines_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.machines_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.machines_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.machines_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.machines_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest racks_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.racks_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.racks_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.racks_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.racks_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest rack_lse_prototypes_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.rack_lse_prototypes_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.rack_lse_prototypes_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.rack_lse_prototypes_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.rack_lse_prototypes_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest machine_lse_prototypes_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.machine_lse_prototypes_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.machine_lse_prototypes_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.machine_lse_prototypes_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.machine_lse_prototypes_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest machine_lses_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.machine_lses_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.machine_lses_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.machine_lses_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.machine_lses_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest rack_lses_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.rack_lses_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.rack_lses_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.rack_lses_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.rack_lses_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest kvms_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.kvms_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.kvms_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.kvms_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.kvms_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest rpms_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.rpms_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.rpms_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.rpms_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.rpms_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest switches_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.switches_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.switches_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.switches_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.switches_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest dracs_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.dracs_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.dracs_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.dracs_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.dracs_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest nics_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.nics_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.nics_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.nics_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.nics_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest dhcps_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.dhcps_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.dhcps_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.dhcps_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.dhcps_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest ips_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.ips_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.ips_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.ips_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.ips_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest state_records_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.state_records_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.state_records_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.state_records_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.state_records_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest vms_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.vms_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.vms_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.vms_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.vms_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest assets_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.assets_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.assets_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.assets_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.assets_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest dutstates_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.dutstates_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.dutstates_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.dutstates_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.dutstates_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest caching_services_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.caching_services_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.caching_services_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.caching_services_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.caching_services_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest machine_lse_deployments_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.machine_lse_deployments_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.machine_lse_deployments_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.machine_lse_deployments_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.machine_lse_deployments_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest scheduling_units_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.scheduling_units_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.scheduling_units_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.scheduling_units_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.scheduling_units_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi

echo "- Populate the BigQuery schema:"
if !(bq mk \
  --use_legacy_sql=false \
  --description "Latest hwid_data_hourly partition" \
  --force=true \
  --view \
  'SELECT *
  FROM `'"${APPID}"'`.ufs.hwid_data_hourly
  WHERE
  _PARTITIONTIME = (
    SELECT MAX(_PARTITIONTIME)
    `'"${APPID}"'`.ufs.hwid_data_hourly
    WHERE
      _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 4 HOUR)
  )'\
  ufs.scheduling_units_latest_hourly); then
  echo ""
  echo ""
  echo "Oh no! You may need to restart from scratch. You can do so with:"
  echo ""
  echo "  bq rm ${APPID}:ufs.hwid_data_latest_hourly"
  echo ""
  echo "and run this script again."
  exit 1
fi
