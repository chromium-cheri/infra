# Copyright 2019 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
PROJECT_PATH := $(patsubst %/,%,$(dir $(MKFILE_PATH)))
APP_PATH := $(PROJECT_PATH)/app/
GCP_PROJECT = cros-lab-inventory
GCP_PROJECT_DEV = cros-lab-inventory-dev

.PHONY: default
default: help

# Uploading
# .PHONY: up-dev
# up-dev:
# 	gae.py upload -A $(GCP_PROJECT_DEV) --app-dir $(APP_PATH) -f
# 	gae.py switch -A $(GCP_PROJECT_DEV) --app-dir $(APP_PATH) -f

# .PHONY: cleanup-dev
# cleanup-dev:
# 	gae.py cleanup -A $(GCP_PROJECT_DEV) --app-dir $(APP_PATH)

# .PHONY: up-prod
# up-prod:
# 	gae.py upload -A $(GCP_PROJECT) --app-dir $(APP_PATH)

# .PHONY: switch-prod
# switch-prod:
# 	gae.py switch -A $(GCP_PROJECT) --app-dir $(APP_PATH)
