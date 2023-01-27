// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate go install go.chromium.org/luci/tools/cmd/assets
//go:generate go install github.com/GoogleCloudPlatform/protoc-gen-bq-schema
//go:generate protoc --bq-schema_out=.  --bq-schema_opt=single-message ../reclient/api/stats/stats.proto --proto_path=../reclient/api
//go:generate assets -ext *.yaml -ext *.schema
package assets
