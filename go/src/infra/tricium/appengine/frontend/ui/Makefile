# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: test
WCT_PATH = ./node_modules/web-component-tester/bin/wct
VULCANIZE_PATH = ./node_modules/vulcanize/bin/vulcanize
GO_WCT_PATH = ../../../../tools/wct

default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' < Makefile

tools:
	npm install

build: vulcanize
	bower install

vulcanize:
	$(VULCANIZE_PATH) elements/tricium-app.html \
		-o elements/tricium-app.vulcanized.html \
		--inline-scripts

clean:
	rm elements/tricium-app.vulcanized.html

lint:
	polymer lint
	eslint $(find elements -name "*.html" -o -name "*.js" | grep -v vulcanized)
	eslint $(find test -name "*.html" -o -name "*.js")

test:
	xvfb-run go run $(GO_WCT_PATH)/wct.go $(GO_WCT_PATH)/monkeypatch.go -base=. -prefix=test/ -chrome=google-chrome

test_persist:
	go run $(GO_WCT_PATH)/wct.go $(GO_WCT_PATH)/monkeypatch.go -base=. -prefix=test/ -chrome=google-chrome -persist
