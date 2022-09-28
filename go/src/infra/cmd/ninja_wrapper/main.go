// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// A thin ninja wrapper that calls ninja.py in depot_tools.
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func getDepotToolsRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

func main() {
	depot_tools, err := getDepotToolsRoot()
	if err != nil {
		log.Fatalf("failed to get depot_tools path %s\n", err)
	}

	cmd := exec.Command(filepath.Join(depot_tools, "ninja.py"), os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatalf("%s\n", err)
	}
}
