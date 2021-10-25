// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command tag_manager scans registered container repo and updates image tags
// based on defined policies.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/google/go-containerregistry/pkg/v1/google"
)

var (
	serviceAccountJSON = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("tag-manager: %s", err)
	}
	log.Printf("tag_manager: Done")
}

func innerMain() error {
	flag.Parse()
	content, err := os.ReadFile(*serviceAccountJSON)
	if err != nil {
		return fmt.Errorf("read credential %q: %s", *serviceAccountJSON, err)
	}
	auth := google.NewJSONKeyAuthenticator(string(content))

	data := []struct {
		images *ImageList
		cfg    *AppConfig
	}{
		{
			MustNewImageList(&gcrRepo{"gcr.io/chromeos-drone-images/drone", auth}),
			NewAppConfig(`^\d{8}T\d{6}-chromeos-test$`, canary, prod),
		},
		{
			MustNewImageList(&gcrRepo{"gcr.io/cros-lab-servers/k8s-metrics", auth}),
			NewAppConfig(`^\d{8}T\d{6}$`),
		},
	}
	var wg sync.WaitGroup
	for _, d := range data {
		wg.Add(1)
		go func(c *AppConfig, i *ImageList) {
			defer wg.Done()
			if err := c.Apply(i); err != nil {
				log.Printf("%q: Apply config failed: %s", i, err)
			}
		}(d.cfg, d.images)
	}
	wg.Wait()
	return nil
}
