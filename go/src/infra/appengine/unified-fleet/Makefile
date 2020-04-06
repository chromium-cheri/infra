# Copyright 2020 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
PROJECT_PATH := $(patsubst %/,%,$(dir $(MKFILE_PATH)))
APP_PATH := $(PROJECT_PATH)
GCP_PROJECT_DEV = unified-fleet-system-dev

# Generate bindings
.PHONY: gen
gen:
	go generate ./...

# Run unittests
.PHONY: test
test:
	go test ./...

# Build and run service locally
.PHONY: dev
dev:
	go build ./cmd/ufs-service/ && ./ufs-service


# Uploading & Switching
.PHONY: up-dev
up-dev:
	gae.py upload -A $(GCP_PROJECT_DEV) --app-dir $(APP_PATH) -f
	gae.py switch -A $(GCP_PROJECT_DEV) --app-dir $(APP_PATH) -f

####################### For GKE ########################

BIN_PATH := $(PROJECT_PATH)/bin
SERVERCMD := $(BIN_PATH)/ufs-service

.setup-bindir:
	rm -rf $(BIN_PATH)
	mkdir -p $(BIN_PATH)

build-server-binary: .setup-bindir
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -v \
		-o $(SERVERCMD) \
		$(PROJECT_PATH)/cmd/ufs-service \

build-docker-image-dev: build-server-binary
	cp $(PROJECT_PATH)/cmd/ufs-service/Dockerfile $(BIN_PATH)/
	gcloud builds submit \
		--tag gcr.io/$(GCP_PROJECT_DEV)/ufs-service \
		--project $(GCP_PROJECT_DEV) \
		$(BIN_PATH)
