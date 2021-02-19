// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

var (
	keepalivedConfigFilePath = flag.String("kad-conf", "/mnt/conf/keepalived/keepalived.conf", "Path to where keepalived.conf should be created.")
	nginxConfigFilePath      = flag.String("nginx-conf", "/mnt/conf/nginx/nginx.conf", "Path to where nginx.conf should be created.")
	serviceAccountJSONPath   = flag.String("service-account", "/creds/service_accounts/artifacts-downloader-service-account.json", "Path to the service account JSON key file.")
	ufsService               = flag.String("ufs-service", "ufs.api.cr.dev", "URL of the UFS service. By default, the prod URL will be used.")
	cacheSizeInGB            = flag.Uint("nginx-cache-size-GB", 750, "The size of nginx cache in GB. By default, it will be set to 750.")
)

var (
	overriddenCacheSize = os.Getenv("CACHE_SIZE_IN_GB")
	nodeIP              = os.Getenv("NODE_IP")
	nodeName            = os.Getenv("NODE_NAME")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatal(err)
	}
	log.Println("Done. Exiting...")
}

func innerMain() error {
	flag.Parse()
	if nodeIP == "" {
		return fmt.Errorf("Current node's IP not found")
	}
	if nodeName == "" {
		return fmt.Errorf("Current node's Name not found")
	}
	if overriddenCacheSize != "" {
		overriddenCacheSize, err := strconv.ParseUint(overriddenCacheSize, 10, 64)
		if err != nil {
			return err
		}
		log.Printf("Nginx cache size overridden from %dGB to %dGB", *cacheSizeInGB, overriddenCacheSize)
		*cacheSizeInGB = uint(overriddenCacheSize)
	}
	// When a backend has not been configured in the UFS, we still need to
	// create non operational configs for nginx and keepalived. Initialize the
	// data variables with no-op template values.
	nData := noOpNginxTemplate
	kData := noOpKeepalivedTemplate
	log.Println("Getting caching service information from UFS...")
	service, err := getCachingServiceFromUFS()
	if err != nil {
		return err
	}
	if service != nil {
		log.Println("Creating nginx.conf...")
		n, err := getNginxConfingurableData(service)
		if err != nil {
			return err
		}
		nc := newConfigBuilder("nginxConfig", nginxTemplate, n)
		nData, err = nc.buildConfig()
		if err != nil {
			return err
		}
		log.Println("Creating keepalived.conf...")
		k, err := getKADConfingurableData(service)
		if err != nil {
			return err
		}
		kc := newConfigBuilder("keepalivedConfig", keepalivedTemplate, k)
		kData, err = kc.buildConfig()
		if err != nil {
			return err
		}
	} else {
		log.Println("Creating non-operational nginx.conf and keepalived.conf...")
	}
	if err := createConfigFile(nData, *nginxConfigFilePath); err != nil {
		return err
	}
	if err := createConfigFile(kData, *keepalivedConfigFilePath); err != nil {
		return err
	}
	return nil
}

// createConfigFile creates the config file.
func createConfigFile(tmplContent, confFilePath string) error {
	f, err := os.Create(confFilePath)
	if err != nil {
		return fmt.Errorf("Error while creating %s: %s", confFilePath, err)
	}
	defer f.Close()
	_, err = f.WriteString(tmplContent)
	if err != nil {
		return fmt.Errorf("Error while writing into %s: %s", confFilePath, err)
	}
	return nil
}
