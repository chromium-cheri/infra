# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: default
default: build

.PHONY:
build:
	@go vet ./...
	@go test ./...
	go build ./...

.PHONY: test
test:
	CGO_ENABLED=1 go test ./...
