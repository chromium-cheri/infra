// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

func main() {
	currAddr, service := getCachingServiceFromUFS()
	data := getConfingurableData(service, currAddr)
	buildConfig("nginx", data)
	buildConfig("keepalived", data)
}
