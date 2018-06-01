# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: test
WCT_PATH = ./node_modules/web-component-tester/bin/wct
VULCANIZE_PATH = ./node_modules/vulcanize/bin/vulcanize

default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' < Makefile

deps:
	bower install
	npm install

build: deps
	$(VULCANIZE_PATH) elements/tricium-app.html \
		-o elements/tricium-app.vulcanized.html \
		--inline-scripts

rpcexplorer:
	cd ../../../../../go.chromium.org/luci/web && ./web.py build rpcexplorer

clean:
	rm elements/tricium-app.vulcanized.html
