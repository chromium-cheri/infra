// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate protoc --go_out=. proxy.proto common.proto

// Generated package name (so this can reside alongside other protocols).
package protocol
