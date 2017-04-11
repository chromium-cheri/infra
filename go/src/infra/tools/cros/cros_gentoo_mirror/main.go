// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements a mirroring application which periodically scrapes
// a Gentoo mirror, identifies files, and uploads them to Google Storage.
package main

import (
	"flag"
	"net/url"
	"os"
	"os/signal"
	"runtime"

	"cloud.google.com/go/storage"
	"golang.org/x/net/context"
	"google.golang.org/api/option"

	"github.com/luci/luci-go/client/authcli"
	"github.com/luci/luci-go/common/auth"
	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/gcloud/gs"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/logging/gologger"
	"github.com/luci/luci-go/hardcoded/chromeinfra"
)

func mainImpl(c context.Context, args []string) error {
	// Logging options.
	var logConfig logging.Config

	// Setup initial auth options.
	var authFlags authcli.Flags
	authOpts := chromeinfra.DefaultAuthOptions()
	authOpts.Scopes = []string{
		auth.OAuthScopeEmail,
		storage.ScopeReadWrite,
	}

	fs := flag.NewFlagSet("", flag.ExitOnError)
	baseURLStr := fs.String("url", "", "The base mirroring URL to crawl (required).")
	gsPathStr := fs.String("gs-path", "", "The base Google Storage path to upload files to.")
	mirrorWorkers := fs.Int("mirror-workers", runtime.NumCPU(), "The number of files to mirror at once.")
	scraperWorkers := fs.Int("scraper-workers", runtime.NumCPU(), "The number of directories to scrape at once.")
	dryRun := fs.Bool("dry-run", false, "If true, don't actually mirror any files.")
	authFlags.Register(fs, authOpts)
	logConfig.AddFlags(fs)
	fs.Parse(args)

	// Install logging.
	c = logConfig.Set(c)

	// Install auth.
	var err error
	if authOpts, err = authFlags.Options(); err != nil {
		return errors.Annotate(err).Reason("failed to resolve auth options").Err()
	}
	a := auth.NewAuthenticator(c, auth.SilentLogin, authOpts)
	tokenSource, err := a.TokenSource()
	if err != nil {
		return errors.Annotate(err).Reason("failed to get token source").Err()
	}

	// Validate base URL.
	if *baseURLStr == "" {
		return errors.New("must supply a base URL (-url)")
	}
	baseURL, err := url.Parse(*baseURLStr)
	if err != nil {
		return errors.Annotate(err).Reason("invalid base URL (-url)").Err()
	}
	switch baseURL.Scheme {
	case "http":
	case "https":
	default:
		return errors.Reason("unsupported base URL scheme %(scheme)q (-url)").
			D("scheme", baseURL.Scheme).
			Err()
	}

	// Validate GS path.
	gsPath := gs.Path(*gsPathStr)
	if gsPath == "" {
		return errors.New("must supply a Google Storage base path (-gs-path)")
	}

	gsClient, err := storage.NewClient(c,
		option.WithTokenSource(tokenSource),
		option.WithUserAgent("cros-scraper"))
	if err != nil {
		return errors.Annotate(err).Reason("failed to create Google Storage client").Err()
	}
	defer func() {
		if err := gsClient.Close(); err != nil {
			logging.WithError(err).Warningf(c, "Failed to close Google Storage client.")
		}
	}()

	c, cancelFunc := context.WithCancel(c)
	defer cancelFunc()

	sigC := make(chan os.Signal, 1)
	signal.Notify(sigC, os.Interrupt)
	defer signal.Stop(sigC)

	go func() {
		interrupted := false
		for sig := range sigC {
			if interrupted {
				os.Exit(1)
			}
			interrupted = true
			logging.Fields{
				"signal": sig,
			}.Warningf(c, "Signal received. Shutting down. Interrupt again for immediate exit.")
			cancelFunc()
		}
	}()

	// Do the mirroring.
	mirror := Mirror{
		Scraper: Scraper{
			URL:     baseURL,
			Workers: *scraperWorkers,
		},
		GSPath:   gsPath,
		GSClient: gsClient,
		DryRun:   *dryRun,
		Workers:  *mirrorWorkers,
	}
	return mirror.Update(c)
}

func main() {
	c := context.Background()
	c = gologger.StdConfig.Use(c)

	if err := mainImpl(c, os.Args[1:]); err != nil {
		errors.Log(c, err)
		os.Exit(1)
	}
}
