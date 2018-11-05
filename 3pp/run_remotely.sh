#!/bin/bash
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -o pipefail

case $1 in
  help|-h|--help)
      cat <<'EOF'
This script is a thin wrapper for running the 3pp recipe on swarming using
`led`.

By default this will:
  * Pull your logged-in email from `luci-auth` to derive a CIPD package
    prefix (if your email is `user@example.com`, this will try to upload
    to `experimental/user_at_example.com`)
  * Synthesize and launch a swarming task with led in the public
    `luci.chromium.try` swarming pool. This swarming task will isolate the
    recipes. It will use the gerrit CL associated with this branch for pulling
    the 3pp package definitions.

Options:
  * Pass additional arguments to the script to pass directly to the
    recipe_engine. In particular:
      * 'to_build=["json","list","of","package","names"]' - This will allow
        you to restrict the packages that are built.
      * 'platform="linux-amd64"' - Allows you to select which CIPD platform
        you're targeting. This will also affect the os dimension selected for
        the led task. By default this will use Windows as the target os (since
        most of our devs have easy local access to Linux/Mac).

Tips:
  * If you end up uploading a bad package to your experimental prefix. You'll
    need to be a CIPD admin to delete them, but you can file a bug and ping
    iannucci@ or vadimsh@ to do this.

BUGS:
  * Currently (as of 2018.11.05) won't work when targetting linux because docker
    isn't configured on these bots :(.

Notes:
  * You will need to give the
    `chromium-try-builder@chops-service-accounts.iam.gserviceaccount.com`
    service account CIPD writer access to the experimental prefix that this
    script derives from your email (e.g.
    `cipd acl-edit -writer email:... experimental/user_at_example.com`)
EOF

      exit 0
    ;;
esac

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null && pwd )"
REPO=$(dirname $SCRIPT_DIR)

LOGIN_EMAIL=$(luci-auth info | awk '/Logged in/{gsub("\.$", "", $4); print $4}')
CIPD_EMAIL=$(sed 's/@/_at_/' <<<"$LOGIN_EMAIL")

# scan for platforms
TARG_OS=Windows
for arg in "$@"; do
  if [[ $arg == platform* ]]; then
    case $arg in
      *linux*)
        TARG_OS=Linux
        ;;
      *mac*)
        TARG_OS=Mac
        ;;
      *windows*)
        TARG_OS=Windows
        ;;
    esac
  fi
done

CL_URL=$(git cl issue --json - 2> /dev/null | python ./run_remotely_slurp_cl.py)

echo Using \$CIPD_PREFIX: experimental/$CIPD_EMAIL
echo Using os:$TARG_OS
echo Using CL $CL_URL

set -x

# pick a super-vanilla builder
led get-builder -canary 'luci.chromium.try:chromium_presubmit' | \
  # Tweak dimensions
  led edit -d builder= -d caches= -d os=$TARG_OS | \
  # Remove unnecessary LUCI properties
  led edit -p buildbucket= | \
  # Remove chromium legacy properties
  led edit -p buildername= -p mastername= -p buildnumber= | \
  # Remove chromium_presubmit properties
  led edit -p repo_name= -p runhooks= | \
  # remove the "cache/builder" cache
  tee | python $SCRIPT_DIR/run_remotely_tweak_task.py | \
  # add the CL
  led edit-crl-cl $CL_URL | \
  # add our properties
  led edit -p 'package_locations=[{"repo": "file://'"$REPO"'", "ref": "HEAD", "subdir": "3pp"}]' | \
  led launch -dump

$REPO/recipes/recipes.py run --workdir $WORKDIR \
  3pp \

  '$recipe_engine/runtime={"is_experimental": true}' \
  package_prefix=$CIPD_EMAIL \
  "$@"
