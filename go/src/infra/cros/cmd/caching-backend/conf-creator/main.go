// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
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
	service := getCachingServiceFromUFS()
	data := getConfingurableData(service)
	buildConfig("nginx", data)
	buildConfig("keepalived", data)
}
