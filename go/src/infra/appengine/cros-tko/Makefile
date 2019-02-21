# Copyright 2019 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

mkfile_path := $(abspath $(lastword $(MAKEFILE_LIST)))
projdir := $(patsubst %/,%,$(dir $(mkfile_path)))

dev:
	gae.py devserver -A dev --app-dir $(projdir)/app/appengine -- --host 0.0.0.0 --port 8082 --admin_port 7999 --log_level debug

up-staging:
	gae.py upload -A  rest-tko-dev --app-dir $(projdir)/app/appengine

switch-staging:
	gae.py switch -A rest-tko-dev --app-dir $(projdir)/app/appengine

versions-cleanup-staging:
	gae.py cleanup -A rest-tko-dev --app-dir $(projdir)/app/appengine

test:
	go test ./...

gen:
	go generate ./...
