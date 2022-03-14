#!/bin/bash
# Copyright 2022 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Releases a CrOS golang bundle to prod.
# Will release either the CI or CTP Golang binaries as defined by
# the `chromeos/infra/ci-uprev-prod` and `chromeos/infra/ctp-uprev-prod`
# builders. These builders can be invoked directly; the primary purpose of this
# script is to show the pending changes.

set -eu

no_changes="No changes pending."
cros_golang_root="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"

if ! type jq >/dev/null; then
  echo "Please install jq, on debian:"
  printf "\tsudo apt install jq\n"
  exit 1
fi

function usage() {
  echo "Usage: $0 {ci|ctp} [-i instanceid] [-f]" >&2
  echo "-f bypasses the prompt" >&2
  exit 1
}

function urlencode() {
  # The sed magic strips color codes.
  echo "$1" | sed 's/\x1b\[[0-9;]*m//g' | jq -sRr @uri
}

function check_bb_auth() {
  if ! bb auth-info > /dev/null; then
    bb auth-login
  fi
}

# Get the git revision associated with a cipd version (dereference it).
cipd_version_to_githash() {
  cipd describe -json-output /proc/self/fd/2 -version "$1" "${sentinel_bundle}" 2>&1 > /dev/null |
    jq -r '.result.tags|map(.tag|select(startswith("git_revision:")))[0]|sub(".*:";"")'
}

# Get the instance id associated with ref.
cipd_ref_to_instance() {
  cipd resolve -version "$1" "${sentinel_bundle}" | sed 's/^[^:]*://g' | awk NF
}

# Print CrOS golang commits pending release to production.
cros-golang-pending() {
  log_fmt="%C(bold blue)%h %C(bold green)[%al]%C(auto)%d %C(reset)%s"
  changes=$(git -C "${cros_golang_root}" log --color --graph --decorate \
      --pretty=format:"${log_fmt}" "${git_prod}".."${git_target}")

  if [ -z "${changes}" ]; then
      echo "${no_changes}"
  else
      while IFS= read -r line; do
        echo -e "  ${line}"
      done <<< "${changes}"
  fi
}

# "Main" function.
prompt="yes"
cipd_target=""
if [[ $# -lt 1 ]]; then
  echo "must select a set of binaries to release (ci or ctp)"
  usage
  exit 1
else
  which_golang="$1"
fi
sentinel_bundle=""
uprev_builder=""

if [[ $1 == "ci" ]] || [[$1 == "CI" ]]; then
  which_golang="CI"
  sentinel_bundle="chromiumos/infra/branch_util/linux-amd64"
  # TODO flip to prod
  uprev_builder="chromeos/infra/ci-uprev-staging"
elif [[ $1 == "ctp"]] || [[$1 == "CTP" ]]; then
  which_golang="CTP"
  sentinel_bundle="chromiumos/infra/phosphorus/linux-amd64"
  uprev_builder="chromeos/infra/ci-uprev-staging"
else
  echo "must select a valid set of binaries to release (ci or ctp)"
  exit 1
fi

# Update to remote.
git -C "${cros_golang_root}" remote update > /dev/null

while getopts "fi:sv" opt; do
  case $opt in
    f) prompt="no";;
    i) cipd_target=$OPTARG;;
    *) usage;;
  esac
done

git_prod=$(cipd_version_to_githash "prod")

if [[ -z "${cipd_target}" ]]; then
  git_target="$(cipd_version_to_githash "staging")"
  cipd_target=$(cipd_ref_to_instance "git_revision:${git_target}")
else
  git_target=$(cipd_version_to_githash "${cipd_target}")
fi

echo "CIPD versions for various packages can be found here: https://chrome-infra-packages.appspot.com/p/chromiumos/infra"
echo

echo "=== Checking for pending changes ==="
printf "Here are the changes from the provided (or default main) environment:\n"
pending=$(cros-golang-pending)
echo "${pending}"
echo
echo "Is your change not listed? It might not have been picked up by the staging builder yet (https://ci.chromium.org/p/chromeos/builders/infra/ci-uprev-staging)."
echo

if [[ $pending == "$no_changes" ]]; then
    echo "No changes pending. Exiting early."
    #exit 0
fi

# TODO(b/217943800): Staging health check.

if [[ "${prompt}" == "yes" ]]; then
 read -rp "Set prod to git @ ${git_target}? (y/N): " answer
 if [[ "${answer^^}" != "Y" ]]; then
   exit 0
 fi
fi

check_bb_auth
output=$(bb add "${uprev_builder}")
uprev_build=$(echo $output | head -n1 | awk '{printf $1}')
packages=$(grep package_name <<< $output | awk '{printf "%s\n", substr($NF, 2, length($NF)-3)}')

email_subject="${which_golang} Golang Release - $(TZ='America/Los_Angeles' date)"
email_message="We've deployed ${which_golang} Golang to prod!

Uprev build: ${uprev_build}

Deployed packages:
${packages}

Here is a summary of the changes:

${pending}"

email_link="https://mail.google.com/mail/?view=cm&fs=1&bcc=chromeos-infra-releases@google.com&to=chromeos-continuous-integration-team@google.com&su=$(urlencode "${email_subject}")&body=$(urlencode "${email_message}")"

echo
echo "Please click this link and send an email to chromeos-infra-releases!"
echo
echo "${email_link}"