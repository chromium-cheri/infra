# Copyright 2018 The LUCI Authors. All rights reserved.
# Use of this source code is governed under the Apache License, Version 2.0
# that can be found in the LICENSE file.

mkfile_path := $(abspath $(lastword $(MAKEFILE_LIST)))
projdir := $(patsubst %/,%,$(dir $(mkfile_path)))

build:
	go vet   $(projdir)/...
	go test  $(projdir)/...
	go build -o=$(projdir)/crosadm $(projdir)/app/crosadm
	go build -o=$(projdir)/adminclient $(projdir)/app/adminclient

gen:
	go generate ./...
