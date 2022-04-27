// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go.chromium.org/luci/server"

	wbxserver "infra/appengine/weetbix/server"
)

func main() {
	modules := wbxserver.Modules()
	server.Main(nil, modules, func(srv *server.Server) error {
		return wbxserver.ServerMain(srv)
	})
}
