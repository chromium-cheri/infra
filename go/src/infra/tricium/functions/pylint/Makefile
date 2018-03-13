# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

OUT_BASE=pylint-deps

.PHONY: test

pylint-parser: python pylint
	go build -o pylint-parser

test: pylint-parser
	./pylint-parser -input=test -output=test-out

pylint.cipd: pylint-parser python pylint
	cipd pkg-build -pkg-def cipd.yaml -out pylint.cipd

python:
	cipd install -root python infra/python/cpython/linux-amd64

pylint:
	PYTHONUSERBASE=pylint pip install --ignore-installed --user pylint

clean:
	rm pylint-parser || true
	rm -rf pylint || true
	rm -rf python || true
	rm -rf test-out || true
	rm pylint.cipd || true
