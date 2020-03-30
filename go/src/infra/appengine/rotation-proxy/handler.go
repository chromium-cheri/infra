// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"net/http"

	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/router"
	rpb "infra/appengine/rotation-proxy/proto"
)

func init() {
	fmt.Println("Inside Init")
	r := router.New()
	standard.InstallHandlers(r)

	var api prpc.Server
	rpb.RegisterRotationProxyServiceServer(&api, &RotationProxyServer{})
	discovery.Enable(&api)
	api.InstallHandlers(r, standard.Base())

	http.DefaultServeMux.Handle("/", r)
}