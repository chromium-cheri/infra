// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"infra/appengine/unified-fleet/app/frontend"
	"infra/appengine/unified-fleet/app/site"
	"log"

	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/server"
)

func main() {
	// Dev server likes to restart a lot, and upon a restart math/rand seed is
	// always set to 1, resulting in lots of presumably "random" IDs not being
	// very random. Seed it with real randomness.
	mathrand.SeedRandomly()
	opts := server.Options{
		ClientAuth: chromeinfra.DefaultAuthOptions(),
	}
	site.SetEnv(&opts)
	log.Printf("opts: %#v", opts)
	srv, err := server.New(context.Background(), opts, nil)
	if err != nil {
		srv.Fatal(err)
	}
	frontend.InstallServices(srv.PRPC)
	if err := srv.ListenAndServe(); err != nil {
		srv.Fatal(err)
	}

	//host := ""
	//port := "8082"
	//if p := os.Getenv("PORT"); p != "" {
	//	port = p
	//}
	//log.Printf("Service running on %s:%s", host, port)
	//if err := http.ListenAndServe(host+":"+port, srv.Routes); err != nil {
	//	log.Fatalf("http.ListenAndServe: %v", err)
	//}
}
