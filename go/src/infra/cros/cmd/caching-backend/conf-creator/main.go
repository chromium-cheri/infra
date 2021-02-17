// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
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
	fmt.Println("Getting caching service information from UFS...")
	service, err := getCachingServiceFromUFS()
	if err != nil {
		panic(err.Error())
	}
	switch {
	case service != nil:
		data, err := getConfingurableData(service)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println("Creating nginx.conf...")
		err = buildNginxConfig(data)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println("Creating keepalived.conf...")
		err = buildKeepalivedConfig(data)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println("Done. Exiting...")
	default:
		fmt.Println("Creating non-operational nginx.conf...")
		err := createConfigFile(noOpNginxTemplate, nginxConfigFilePath)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println("Creating non-operational keepalived.conf...")
		err = createConfigFile(noOpKeepalivedTemplate, keepalivedConfigFilePath)
		if err != nil {
			panic(err.Error())
		}
	}
}
