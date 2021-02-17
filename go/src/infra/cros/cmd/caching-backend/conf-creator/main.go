// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"os"
)

var (
	cacheSizeInGB            = os.Getenv("CACHE_SIZE_IN_GB")
	keepalivedConfigFilePath = os.Getenv("KEEPALIVED_CONFIG_FILE_PATH")
	nodeIP                   = os.Getenv("NODE_IP")
	nodeName                 = os.Getenv("NODE_NAME")
	nginxConfigFilePath      = os.Getenv("NGINX_CONFIG_FILE_PATH")
	serviceAccountJSONPath   = os.Getenv("SERVICE_ACCOUNT_JSON_PATH")
	ufsService               = os.Getenv("UFS_SERVICE")
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Done. Exiting...")
}

func innerMain() error {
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
		err = buildNginxConfig(data)
		if err != nil {
			return err
		}
		fmt.Println("Creating keepalived.conf...")
		err = buildKeepalivedConfig(data)
		if err != nil {
			return err
		}
	} else {
		fmt.Println("Creating non-operational nginx.conf...")
		err := createConfigFile(noOpNginxTemplate, nginxConfigFilePath)
		if err != nil {
			return err
		}
		fmt.Println("Creating non-operational keepalived.conf...")
		err = createConfigFile(noOpKeepalivedTemplate, keepalivedConfigFilePath)
		if err != nil {
			return err
		}
	}
	return nil
}
