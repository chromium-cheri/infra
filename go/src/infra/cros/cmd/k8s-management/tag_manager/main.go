// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command tag_manager scans registered container repo and updates image tags
// based on defined policies.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/google"
)

var (
	serviceAccountJSON = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("tag_manager: %s", err)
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
		repo *gcrRepo
		cfg  *appConfig
	}{
		{
			&gcrRepo{"gcr.io/chromeos-drone-images/drone", auth},
			newAppConfig(`^\d{8}T\d{6}-chromeos-test$`, canary, prod),
		},
		{
			&gcrRepo{"gcr.io/cros-lab-servers/k8s-metrics", auth},
			newAppConfig(`^\d{8}T\d{6}$`),
		},
	}
	ch := make(chan string, len(data))
	var wg sync.WaitGroup
	for _, d := range data {
		wg.Add(1)
		go func(c *appConfig, r *gcrRepo) {
			defer wg.Done()
			if err := applyConfig(c, r); err != nil {
				log.Printf("%q: Apply config failed: %s", r, err)
				ch <- fmt.Sprintf("%q", r)
			}
		}(d.cfg, d.repo)
	}
	wg.Wait()
	close(ch)
	var names []string
	for n := range ch {
		names = append(names, n)
	}
	if len(names) > 0 {
		return fmt.Errorf("apply failed on %s", strings.Join(names, ", "))
	}
	return nil
}

// applyConfig applies the application config to the images of the remote repo.
func applyConfig(c *appConfig, repo *gcrRepo) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t, err := repo.list(ctx)
	if err != nil {
		return fmt.Errorf("apply config to %q: %s", repo, err)
	}

	if err := c.apply(newImageList(repo.name, t.Manifests)); err != nil {
		return fmt.Errorf("apply config to %q: %s", repo, err)
	}
	if err := c.updateRemote(repo); err != nil {
		return fmt.Errorf("apply config to %q: %s", repo, err)
	}
	return nil
}
