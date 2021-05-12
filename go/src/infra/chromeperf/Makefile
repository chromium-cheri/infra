# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

all: gen
	go build ./alert_groups/...

test: gen
	go test ./alert_groups/...

gen:
	go generate ./alert_groups/...
