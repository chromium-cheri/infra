// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"infra/appengine/unified-fleet/app/frontend"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/server"
)

// RunLocal indicates if it's running locally.
var RunLocal = false

func main() {
	// Dev server likes to restart a lot, and upon a restart math/rand seed is
	// always set to 1, resulting in lots of presumably "random" IDs not being
	// very random. Seed it with real randomness.
	mathrand.SeedRandomly()
	opts := server.Options{
		ClientAuth: chromeinfra.DefaultAuthOptions(),
	}
	setGAEEnv(&opts)
	log.Printf("opts: %#v", opts)
	srv, err := server.New(context.Background(), opts, nil)
	if err != nil {
		srv.Fatal(err)
	}
	//mwBase := standard.Base().Extend(config.Middleware)
	//frontend.InstallHandlers(srv.Routes, mwBase)
	frontend.InstallServices(srv.PRPC)
	//if err := srv.ListenAndServe(); err != nil {
	//	srv.Fatal(err)
	//}

	//r := router.New()

	// Install auth, config and tsmon handlers.
	//standard.InstallHandlers(r)
	//frontend.InstallHandlers(r, mwBase)

	//http.DefaultServeMux.Handle("/", r)

	//appengine.Main()

	port := "8082"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	host := ""
	if true {
		host = "127.0.0.1"
	}
	log.Printf("host: %s", host)
	if err := http.ListenAndServe(host+":"+port, srv.Routes); err != nil {
		log.Fatalf("http.ListenAndServe: %v", err)
	}
}

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults.
var DefaultAuthOptions = chromeinfra.SetDefaultAuthOptions(auth.Options{
	SecretsDir: SecretsDir(),
})

// SecretsDir customizes the location for auth-related secrets.
func SecretsDir() string {
	configDir := os.Getenv("XDG_CACHE_HOME")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".cache")
	}
	return filepath.Join(configDir, "xixuan", "auth")
}

func setGAEEnv(o *server.Options) {
	o.FromGAEEnv()
	//o.AuthServiceHost = "chrome-infra-auth-dev.appspot.com"
	o.Prod = false
	//if os.Getenv("GAE_APPLICATION") == "" {
	//	return
	//}
	//o.GAE = true
	//o.Prod = true
	//o.Hostname = fmt.Sprintf("%s-%s-%s",
	//	os.Getenv("GAE_SERVICE"),
	//	os.Getenv("GAE_DEPLOYMENT_ID"),
	//	os.Getenv("GAE_INSTANCE")[:8],
	//)

	//o.HTTPAddr = fmt.Sprintf("0.0.0.0:%s", os.Getenv("PORT"))
	//o.CloudProject = os.Getenv("GOOGLE_CLOUD_PROJECT")
	//o.ClientAuth.ServiceAccountJSONPath = auth.GCEServiceAccount
	//o.TsMonServiceName = os.Getenv("GOOGLE_CLOUD_PROJECT")
	//o.TsMonJobName = os.Getenv("GAE_SERVICE")
	//o.ContainerImageID = fmt.Sprintf("appengine/%s/%s:%s",
	//	os.Getenv("GOOGLE_CLOUD_PROJECT"),
	//	os.Getenv("GAE_SERVICE"),
	//	os.Getenv("GAE_VERSION"),
	//)
}
