// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
//go:generate go install go.chromium.org/luci/grpc/cmd/cproto
//go:generate cproto -disable-grpc -proto-path reclient/api reclient/api/proxy
//go:generate cproto -disable-grpc -proto-path reclient/api reclient/api/stats
package ninjalog
