#!/bin/bash

# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

TOOL="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"/test-findit.sh

if [[ $# -lt 1 ]]
then
  echo
  echo "Specify a known good rev, and optionally a test name and "
  echo " a number of repeats (defaults to 10)"
  echo
  echo "E.g. "
  echo "  bisect-findit.sh a12388c "
  echo "  bisect-findit.sh a12388c testFailureLogNotFound"
  echo "  bisect-findit.sh a12388c testFailureLogNotFound 30"
  exit 1
fi

# Test 10 times by default, overridable by $3
FINDIT_FLAKE_REPS=$3
FINDIT_FLAKE_REPS=${FINDIT_FLAKE_REPS:-10}

# Change directory to the root  (infra/infra)
cd `git rev-parse --show-toplevel`

# Bail out if the tree is dirty.
[[ $(git diff --shortstat 2> /dev/null | tail -n1) == "" ]] || { \
  echo 'Bailing out due to dirty tree, commit or stash and try again.'\
  ; exit 1; }

# Bisect from the good revision (param) to ToT
git bisect start origin/master $1
git bisect run $TOOL $FINDIT_FLAKE_REPS $2

git bisect visualize
git bisect reset
