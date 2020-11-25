// Copyright 2020 The Chromium Authors.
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

// This is a Pinpoint RPC client which allows us to start Pinpoint jobs from the commandline.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/coreos/go-oidc/oidc"
	"github.com/maruel/subcommands"
	"google.golang.org/grpc/credentials"
)

var (
	serviceDomain = flag.String("pinpoint-service", "pinpoint-dev.endpoints.chromeperf.cloud.goog", "domain hosting the Pinpoint service to interact with")
	providerUrl   = flag.String("oidc-issuer", "https://accounts.google.com", "openid connect provider issuer URL")
	authScopes    = []string{oidc.ScopeOpenID}
)

type pinpointApp struct {
	*subcommands.DefaultApplication
	log                   *log.Logger
	pinpointClientFactory *pinpointClientFactory
}

func (p *pinpointApp) GetLog() *log.Logger {
	return p.log
}

var application = &subcommands.DefaultApplication{
	Name:  "pinpoint",
	Title: "Pinpoint command-line interface",
	Commands: []*subcommands.Command{
		experimentCmd,
	},
}

func main() {
	log.SetFlags(log.Lmicroseconds | log.Lshortfile | log.Lmsgprefix)
	pool, err := x509.SystemCertPool()
	if err != nil {
		log.Fatalf("Failed using system cert pool: %v", err)
	}
	homeEnv, found := os.LookupEnv("HOME")
	if !found {
		homeEnv = "/tmp"
	}
	cacheDir, found := os.LookupEnv("PINPOINT_CACHE_DIR")
	if !found {
		cacheDir = filepath.Join(homeEnv, ".cache", "pinpoint-cli")
	}

	tCache, err := newTokenCache(filepath.Join(cacheDir, "id_token"), nil)
	if err != nil {
		log.Fatalf("Failed to create token cache: %s", err)
	}
	tlsCreds := credentials.NewTLS(&tls.Config{
		ServerName: *serviceDomain,
		RootCAs:    pool,
	})
	endpoint := fmt.Sprintf("%s:%d", *serviceDomain, 443)

	// We're setting up the client factory here, so that the end commands
	// do the connection on-demand. If we ever need to support a scripting
	// interface where we allow multiple requests to be made by the runner
	// concurrently, then we're good with that scenario too.
	f := newPinpointClientFactory(endpoint, tCache, tlsCreds)
	defer f.Closer()

	// Now run the actual application and any registered subcommands.
	p := &pinpointApp{
		application,
		log.New(os.Stderr, "pinpoint", log.Lmicroseconds|log.Lshortfile|log.Lmsgprefix),
		f,
	}
	os.Exit(subcommands.Run(p, nil))
}
