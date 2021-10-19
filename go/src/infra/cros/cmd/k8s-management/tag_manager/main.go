// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implement the command of `tag_manager`.
// The `tag_manager` command scans registered container repo and updates image
// tags based on defined policies.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/google"
)

var (
	serviceAccountJSON = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("tag-manager: %s", err)
	}
}

func innerMain() error {
	flag.Parse()
	content, err := os.ReadFile(*serviceAccountJSON)
	if err != nil {
		return fmt.Errorf("read credential %q: %s", *serviceAccountJSON, err)
	}
	auth := google.NewJSONKeyAuthenticator(string(content))
	applyConfigs(auth)
	return nil
}

func applyConfigs(auth authn.Authenticator) {
	data := []struct {
		app *AppConfig
		// The order of reserved tags matters that the tag being depended on
		// must be added before all its dependencies, because that's the same
		// order we check policies. For example, tag 'prod' depends on 'canary',
		// so must add 'canary' first and then 'prod'.
		tags []reservedTag
	}{
		{
			MustNewAppConfig(&gcrRepo{"gcr.io/chromeos-drone-images/drone", auth}, `^\d{8}T\d{6}-chromeos-test$`),
			[]reservedTag{canary, prod},
		},
		{
			MustNewAppConfig(&gcrRepo{"gcr.io/cros-lab-servers/k8s-metrics", auth}, `^\d{8}T\d{6}$`),
			nil,
		},
	}
	var wg sync.WaitGroup
	for _, d := range data {
		wg.Add(1)
		go func(a *AppConfig, t []reservedTag) {
			defer wg.Done()
			if _, err := a.Apply(t...); err != nil {
				log.Printf("%q: Apply(%v) failed: %s", a, t, err)
			}
		}(d.app, d.tags)
	}
	wg.Wait()
}
