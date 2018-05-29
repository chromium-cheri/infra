# Copyright 2018 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

mkfile_path := $(abspath $(lastword $(MAKEFILE_LIST)))
projdir := $(patsubst %/,%,$(dir $(mkfile_path)))

up:
	gae.py upload -A luci-migration --app-dir $(projdir)/app

switch:
	gcloud --project luci-migration app versions migrate $$(gae.py version -A luci-migration --app-dir $(projdir)/app)
