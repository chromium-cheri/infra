# Copyright 2019 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
PROJECT_PATH := $(patsubst %/,%,$(dir $(MKFILE_PATH)))
UI_APP_PATH := $(PROJECT_PATH)
GO_APP_PATH := $(PROJECT_PATH)/../../appengine
GCP_PROJECT = cros-lab-inventory
GCP_PROJECT_DEV = cros-lab-inventory-dev

.PHONY: default
default: help

.PHONY: help
help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_.]*:/s/:.*//p' <Makefile

.PHONY: deps
deps:
	npm install --no-save
	npm run build

# Uploading
.PHONY: up-dev
up-dev: deps
	gcloud app deploy --promote $(PROJECT_PATH)/app.stage.yaml \
	$(GO_APP_PATH)/dispatch.yaml --project $(GCP_PROJECT_DEV)

.PHONY: up-prod
up-prod: deps
	gcloud app deploy --promote $(PROJECT_PATH)/app.prod.yaml \
	$(GO_APP_PATH)/dispatch.yaml --project $(GCP_PROJECT_DEV)
