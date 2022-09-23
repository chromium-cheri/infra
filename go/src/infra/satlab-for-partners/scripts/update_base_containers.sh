#!/bin/bash
# Copyright 2022 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# This file is used to upload the containers in our base containers repo found at 
# https://pantheon.corp.google.com/artifacts/docker/chromeos-partner-moblab/us/satlab-for-partners-base?project=chromeos-partner-moblab
set -x
set -e
BUILD_CONTAINER_REGISTRY=us-docker.pkg.dev/chromeos-partner-moblab/satlab-for-partners-base

CONTAINERS=(
    golang:1.17.13-buster
    )
for container in ${CONTAINERS[@]}
do
    docker pull "${container}"
    docker tag "${container}" "${BUILD_CONTAINER_REGISTRY}/${container}"
    docker push "${BUILD_CONTAINER_REGISTRY}/${container}"
done