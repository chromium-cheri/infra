// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/google"
	"gopkg.in/yaml.v2"
)

var (
	serviceAccountJSON = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
)

func main() {
	if err := innerMain(); err != nil {
		log.Printf("tag-manager: %s", err)
	}
}

type rawAppConfig struct {
	Repo       string   `yaml:"repo"`
	TagPattern string   `yaml:"tag_pattern"`
	Tags       []string `yaml:"tags"`
}

func innerMain() error {
	flag.Parse()
	content, err := os.ReadFile(*serviceAccountJSON)
	if err != nil {
		return fmt.Errorf("read credential %q: %s", *serviceAccountJSON, err)
	}
	auth := google.NewJSONKeyAuthenticator(string(content))

	data := []rawAppConfig{}
	err = yaml.Unmarshal([]byte(appYAMLData), &data)
	if err != nil {
		return fmt.Errorf("load app config yaml: %s", err)
	}

	applyConfigs(data, auth)
	return nil
}

func applyConfigs(data []rawAppConfig, auth authn.Authenticator) {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, d := range data {
		wg.Add(1)
		go func(d rawAppConfig) {
			defer wg.Done()
			tobj, err := tagToObject(d.Tags)
			if err != nil {
				log.Printf("%q: Load app config failed: %s", d.Repo, err)
				return
			}

			r := gcrRepo{name: d.Repo, auth: auth}
			a, err := NewAppConfig(ctx, &r, d.TagPattern, tobj...)
			if err != nil {
				log.Printf("%q: Create app config failed: %s", d.Repo, err)
				return
			}
			if err := a.Apply(ctx); err != nil {
				log.Printf("%q: Apply app config failed: %s", d.Repo, err)
			}
		}(d)
	}
	wg.Wait()
}

func tagToObject(tags []string) ([]*reservedTag, error) {
	results := []*reservedTag{}
	for _, t := range tags {
		obj, ok := tagDefined[t]
		if !ok {
			return nil, fmt.Errorf("tag %q is not defined", t)
		}
		results = append(results, obj)
	}
	return results, nil
}
