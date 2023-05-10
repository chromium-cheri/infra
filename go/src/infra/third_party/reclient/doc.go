// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package reclient provides protocol buffer message for reproxy.
package reclient

//go:generate ../../../scripts/install-protoc-gen-go
//go:generate protoc -I. -I$(go list -m -f '{{.Dir}}' github.com/bazelbuild/remote-apis-sdks) --go_out=. --go_opt=Mgo/api/command/command.proto=github.com/bazelbuild/remote-apis-sdks/go/api/command --go_opt=paths=source_relative api/**/*.proto
//go:generate protoc -I. -I$(go list -m -f '{{.Dir}}' github.com/bazelbuild/remote-apis-sdks) --go-grpc_out=. --go-grpc_opt=Mgo/api/command/command.proto=github.com/bazelbuild/remote-apis-sdks/go/api/command --go-grpc_opt=paths=source_relative api/**/*.proto
