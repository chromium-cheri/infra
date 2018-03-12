#!/bin/bash

readonly SCRIPT_DIR=$(realpath "$(dirname "${0}")")
readonly OUT_DIR="$SCRIPT_DIR/out"

echo "Putting python and pylint in $OUT_DIR/bin"

cipd install -root "$OUT_DIR" infra/python/cpython/linux-amd64

PYTHONUSERBASE="$OUT_DIR" \
        pip install --ignore-installed --user pylint
