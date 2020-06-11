# Copyright 2020 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
PROJECT_PATH := $(patsubst %/,%,$(dir $(MKFILE_PATH)))
APP_PATH := $(PROJECT_PATH)

define help_message
Helpers for managing shivas CLI tool in $(PROJECT_PATH):
  gen: 		regenerate all go bindings
  test: 	run all unittests
  cover: 	generate code coverage report
  build: 	build the shivas tool
  dev: 		build the shivas tool in dev mode
endef

.PHONY: help
help:
	$(info $(help_message))

# Generate bindings
.PHONY: gen
gen:
	go generate ./...

# Run unittests
.PHONY: test
test:
	go test ./... -coverprofile=coverage.out

# Check Code coverage
.PHONY: cover
cover:
	go tool cover -func=coverage.out

.PHONY: build
build:
	go build

.PHONY: dev
dev:
	go build -tags='dev'
