# Copyright (c) 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Generates Python proto bindings using *.proto files located in luci-go repo.
# Assumes you are running this in infra_internal gclient checkout.

GCLIENT_ROOT=$(shell gclient root)
INFRA=$(GCLIENT_ROOT)/infra
LUCI_GO=$(INFRA)/go/src/go.chromium.org/luci

all: py

$(INFRA)/cipd/protoc:
	cd $(INFRA) && gclient runhooks

py: $(INFRA)/cipd/protoc
	$(INFRA)/cipd/protoc \
		$(LUCI_GO)/buildbucket/proto/build.proto \
		$(LUCI_GO)/buildbucket/proto/step.proto \
		$(LUCI_GO)/buildbucket/proto/common.proto \
		$(LUCI_GO)/cq/api/config/v2/cq.proto \
		$(LUCI_GO)/common/proto/options.proto \
		--proto_path $(INFRA)/go/src \
		--proto_path $(LUCI_GO)/grpc/proto \
		--python_out ./
	git -C $(LUCI_GO) rev-parse HEAD > luci-go.revision

help: $(INFRA)/cipd/protoc
	$(INFRA)/cipd/protoc --help
