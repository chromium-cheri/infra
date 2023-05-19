// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"infra/cros/internal/gerrit"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

func main() {
	// Set up
	ctx := context.Background()
	authOpts := chromeinfra.DefaultAuthOptions()
	var gerritClient gerrit.Client

	// Get authed gerrit client
	authedClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts).Client()
	if err != nil {
		log.Printf("Please run `luci-auth login` and sign in with your @google.com account")
		log.Printf(fmt.Sprintf("Error: %s", err))
		os.Exit(1)
	}

	if gerritClient, err = gerrit.NewClient(authedClient); err != nil {
		log.Printf("Failed to create gerrit client")
		log.Printf(fmt.Sprintf("Error: %s", err))
	}

	// Get the list of relatedChanges for a sample patch.
	host := "https://chromium-review.googlesource.com"
	changeNumber := 4508965
	relatedChanges, err := gerritClient.GetRelatedChanges(ctx, host, changeNumber)

	if err != nil {
		log.Printf(fmt.Sprintf("Failed to GetRelatedChanges(ctx, %s, %d):", host, changeNumber))
		log.Printf(fmt.Sprintf("Error: %s", err.Error()))
		os.Exit(1)
	}

	numberOfRelatedChanges := len(relatedChanges)

	log.Printf("Found %d related changes for host: %s change: %d", numberOfRelatedChanges, host, changeNumber)
}
