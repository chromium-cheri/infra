#!/usr/bin/env bash

# This is a simple integration test.
# It stands up karteserver and check that it
# responds to a hello world request.
#
# As written, this test is only designed to be
# run locally.

# Write test plan.
echo "1..1"

# die: write lines of error messages to stderr
# then exit with exit status 1 (nonconfigurable)
die() {
  1>&2 printf '%s\n' "$@"
  exit 1
}

# cleanup cleans up the task in the global variable
# cpid, which should be the karte server.
# Harmlessly does nothing if cipd is not set.
cleanup() {
  kill -2 "$cpid" 1>/dev/null 2>/dev/null
}
trap 'kill -2 "$cpid"' EXIT

# Navigate to the project root.
cd -P -- "$(dirname "$0")" || die 'cannot find own directory'
cd -P .. || die 'cannot chdir'
test -f ./GNUmakefile || die 'not in project root'
test -f ./cmd/karteserver/karteserver || die 'no karteserver executable'


# Quietly run the karteserver in the background and wait for it to
# be ready.
(timeout 20s ./cmd/karteserver/karteserver 1>/dev/null 2>/dev/null)&
cpid=$!
sleep 1

response="$(curl localhost:8800/hello-world 2>&1)" || die 'test failed'
printf '%s\n' "$response" | grep -q 'Hello world' || die 'unexpected response'
echo "ok 1"
exit 0
