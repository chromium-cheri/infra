#!/bin/bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

RULESET_PROJECT="terraform-linters"
RULESET_GCP_NAME="tflint-ruleset-google"
RULESET_GCP_REPO="${RULESET_PROJECT}/${RULESET_GCP_NAME}"

# Get latest release tag through github API
github_latest_release() {
  curl --silent "https://api.github.com/repos/$1/releases/latest" | # Get latest release from GitHub api
    grep '"tag_name":' |                                            # Get tag line
    sed -E 's/.*"([^"]+)".*/\1/'                                    # Pluck JSON value
}

PREFIX="$1"

# Build tflint binary
mkdir dist
go build -o dist/tflint
cp dist/tflint "${PREFIX}"/tflint.bin

# Build wrapper around tflint to set the plugin directory to ours
mkdir "${PREFIX}"/plugins
cat <<EOF> "${PREFIX}"/tflint
#!/usr/bin/env bash
# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

SCRIPT_DIR="\$( cd "\$( dirname "\${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
TFLINT_PLUGIN_DIR="\${SCRIPT_DIR}"/plugins "\${SCRIPT_DIR}"/tflint.bin "\$@"
EOF

chmod a+x "${PREFIX}"/tflint

# Download and build rulesets to bundle with the package
gcp_ruleset_version=$(github_latest_release "${RULESET_GCP_REPO}")
git clone "https://github.com/${RULESET_GCP_REPO}.git" --branch "${gcp_ruleset_version}"

(
    cd "${RULESET_GCP_NAME}"
    go build
    mv "${RULESET_GCP_NAME}" "${PREFIX}"/plugins
)
