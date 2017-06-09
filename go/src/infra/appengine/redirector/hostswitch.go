// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"net/http"

	"github.com/luci/luci-go/server/router"
)

// HostSwitch is a handler that routes to sub-handlers depending on the Host
// request header.
// Copied from https://github.com/julienschmidt/httprouter#multi-domain--sub-domains.
type HostSwitch map[string]*router.Router

func MakeHostSwitchHandler(hs HostSwitch) router.Handler {
	return func(c *router.Context) {
		if router := hs[c.Request.Host]; router != nil {
			router.ServeHTTP(c.Writer, c.Request)
		} else {
			http.Error(c.Writer, "Forbidden", http.StatusForbidden)
		}
	}
}
