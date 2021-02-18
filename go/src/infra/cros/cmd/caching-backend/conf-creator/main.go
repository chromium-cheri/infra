// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

var (
	keepalivedConfigFilePath = flag.String("kad-conf", "/tmp/keepalived_conf_storage/keepalived.conf", "Path to where keepalived.conf should be created.")
	nginxConfigFilePath      = flag.String("nginx-conf", "/tmp/nginx_conf_storage/nginx.conf", "Path to where nginx.conf should be created.")
	serviceAccountJSONPath   = flag.String("service-account", "/creds/service_accounts/artifacts-downloader-service-account.json", "Path to the service account JSON key file.")
	ufsService               = flag.String("ufs-service", "ufs.api.cr.dev", "URL of the UFS service. By default, the prod URL will be used.")
	cacheSizeInGB            = flag.String("nginx-cache-size", "750", "The size of nginx cache in GB. By default, it will be set to 750.")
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
	fmt.Println("Done. Exiting...")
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
		log.Printf("Nginx cache size overridden from %sGB to %sGB", *cacheSizeInGB, overriddenCacheSize)
		*cacheSizeInGB = overriddenCacheSize
	}
	fmt.Println("Getting caching service information from UFS...")
	service, err := getCachingServiceFromUFS()
	if err != nil {
		return err
	}
	if service != nil {
		data, err := getConfingurableData(service)
		if err != nil {
			return err
		}
		fmt.Println("Creating nginx.conf...")
		if err = buildNginxConfig(data); err != nil {
			return err
		}
		fmt.Println("Creating keepalived.conf...")
		if err = buildKeepalivedConfig(data); err != nil {
			return err
		}
	} else {
		// When a backend has not been configured in the UFS, we still need to
		// create non operational configs for nginx and keepalived.
		fmt.Println("Creating non-operational nginx.conf...")
		if err := createConfigFile(noOpNginxTemplate, *nginxConfigFilePath); err != nil {
			return err
		}
		fmt.Println("Creating non-operational keepalived.conf...")
		if err = createConfigFile(noOpKeepalivedTemplate, *keepalivedConfigFilePath); err != nil {
			return err
		}
	}
	return nil
}
