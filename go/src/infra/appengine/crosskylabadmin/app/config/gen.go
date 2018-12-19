// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// .... Install required tools from infra checkout ....
//go:generate go install go.chromium.org/luci/grpc/cmd/cproto

// .... Generate stuff ....
//go:generate cproto

// .... Make sure goimports doesn't create trivial diffs later ....
//go:generate goimports -w .

// Package config contains service configuration endpoints and data definition
// for crosskylabadmin.
package config
