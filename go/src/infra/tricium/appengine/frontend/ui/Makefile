# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: test
GO_WCT_PATH = ../../../../tools/wct

default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' < Makefile

package-lock.json: package.json
	npm install

build: package-lock.json
	polymer build

serve: package-lock.json
	polymer serve --npm --module-resolution=node

lint: package-lock.json
	polymer lint
	eslint $(find src -name "*.js")
	eslint $(find test -name "*.js")

test: package-lock.json
	xvfb-run go run $(GO_WCT_PATH)/wct.go \
		$(GO_WCT_PATH)/monkeypatch.go \
		-base=. -prefix=test/ -chrome=google-chrome

test_persist: package-lock.json
	go run $(GO_WCT_PATH)/wct.go \
		$(GO_WCT_PATH)/monkeypatch.go \
		-base=. -prefix=test/ -chrome=google-chrome -persist

clean:
	rm -rf build || true
