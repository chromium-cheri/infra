#!/bin/bash

# invoke gae.py with the system python2 interpreter
# inside the go infra virtual environment
# by default the go infra virtual environment puts its own python interpreter first

test -n "$VIRTUAL_ENV" || { 1>&2 echo 'gae.py wrapper must be invoked from inside go-infra virtualenv'; exit 1; } 

test -x /usr/bin/python2 || { 1>&2 echo 'no python2'; exit 1; }

gae="$(type gae.py | sed -e 's/^gae.py is //')"
test -e "$gae" || { 1>&2 echo "unable to locate gae.py at ${gae}"; exit 1; }

/usr/bin/python2 "$gae" "$@"
