#!/usr/bin/env bash

# Check if Karte can start.

# Write test plan.
echo "1..1"

# die: write lines of error messages to stderr
# then exit with exit status 1 (nonconfigurable)
die() {
  1>&2 printf '%s\n' "$@"
  exit 1
}

# Navigate to the project root.
cd -P -- "$(dirname "$0")" || die 'cannot find own directory'
cd -P .. || die 'cannot chdir'
test -f ./GNUmakefile || die 'not in project root'
test -f ./cmd/karteserver/karteserver || die 'no karteserver executable'

timeout 5s ./cmd/karteserver/karteserver 1>/dev/null 2>/dev/null
status="$?"

case "$status" in
    124)
        echo "ok 1";;
    *)
        echo "not ok 1";;
esac
