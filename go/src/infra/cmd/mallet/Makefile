# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

mallet:
	@$(RM) -rf ./mallet
	env CGO_ENABLED=0 go build -o ./mallet -- .

test:
	go test ./...

clean:
	$(RM) ./mallet

vet:
	go vet ./...

fmt:
	go fmt ./...
