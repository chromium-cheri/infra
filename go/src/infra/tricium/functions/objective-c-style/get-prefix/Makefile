# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

.PHONY: test clean

get-prefix:
	go build

test: get-prefix
	./get-prefix -input=test -output=out

clean:
	rm -rf out get-prefix
