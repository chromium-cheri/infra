# Copyright 2021 The Chromium OS Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: satlab
satlab:
	@if test -f ./devscripts/pre-satlab 2>/dev/null; then ./devscripts/pre-satlab; fi
	go build -o satlab -- .
	@if test -f ./devscripts/post-satlab 2>/dev/null; then ./devscripts/post-satlab; fi

.PHONY: test
test:
	@if test -f ./devscripts/pre-test 2>/dev/null; then ./devscripts/pre-test; fi
	go test ./...
	@if test -f ./devscripts/post-test 2>/dev/null; then ./devscripts/post-test; fi

.PHONY: check
check: test

.PHONY: clean
clean:
	@if test -f ./devscripts/pre-clean 2>/dev/null; then ./devscripts/pre-clean; fi
	$(RM) ./satlab
	@if test -f ./devscripts/post-clean 2>/dev/null; then ./devscripts/post-clean; fi

.PHONY: vet
vet:
	@if test -f ./devscripts/pre-vet 2>/dev/null; then ./devscripts/pre-vet; fi
	go vet ./...
	@if test -f ./devscripts/post-vet 2>/dev/null; then ./devscripts/post-vet; fi

.PHONY: fmt
fmt:
	@if test -f ./devscripts/pre-fmt 2>/dev/null; then ./devscripts/pre-fmt; fi
	go fmt ./...
	@if test -f ./devscripts/post-fmt 2>/dev/null; then ./devscripts/post-fmt; fi
