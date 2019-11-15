# Copyright 2018 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

mkfile_path := $(abspath $(lastword $(MAKEFILE_LIST)))
projdir := $(patsubst %/,%,$(dir $(mkfile_path)))

dev:
	./GAE.SH devserver -A dev --app-dir $(projdir)/app/appengine -- --host 0.0.0.0 --port 8082 --admin_port 7999 --log_level debug

up-prod:
	./GAE.SH upload -A chromeos-skylab-bot-fleet --app-dir $(projdir)/app/appengine

switch-prod:
	./GAE.SH switch -A chromeos-skylab-bot-fleet --app-dir $(projdir)/app/appengine

versions-cleanup-prod:
	./GAE.SH cleanup -A chromeos-skylab-bot-fleet --app-dir $(projdir)/app/appengine

up-staging:
	./GAE.SH upload -A skylab-staging-bot-fleet --app-dir $(projdir)/app/appengine

switch-staging:
	./GAE.SH switch -A skylab-staging-bot-fleet --app-dir $(projdir)/app/appengine

versions-cleanup-staging:
	./GAE.SH cleanup -A skylab-staging-bot-fleet --app-dir $(projdir)/app/appengine

test:
	go test ./...

gen:
	go generate ./...
