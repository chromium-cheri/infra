// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"os"

	"infra/libs/skylab/inventory"
)

func parseArgs() string {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, `Verify skylab inventory.
Usage: verify DATA_DIR`)
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(-1)
	}
	dir := flag.Arg(0)

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, fmt.Sprintf("Directory %q doesn't exist.",
			dir))
		os.Exit(-1)
	}
	return dir
}

func mainWithRC() int {
	dataDir := parseArgs()
	labResult, err := inventory.VerifyLabInventoryOrder(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	infraResult, err := inventory.VerifyInfraInventoryOrder(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if labResult && infraResult {
		fmt.Println("Skylab inventory verification passed!")
		return 0
	}

	fmt.Println("Skylab inventory verification failed!")
	return 1

}

func main() {
	os.Exit(mainWithRC())
}
