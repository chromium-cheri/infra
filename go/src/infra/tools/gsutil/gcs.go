// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"cloud.google.com/go/storage"

	"go.chromium.org/luci/auth"

	"google.golang.org/api/option"
)

func parseURL(url string) (bucket string, object string, err error) {
	if !strings.HasPrefix(url, "gs://") {
		err = fmt.Errorf("URL %q must begin with \"gs://\"", url)
		return
	}
	components := strings.Split(strings.TrimPrefix(url, "gs://"), "/")
	if len(components) <= 1 {
		err = fmt.Errorf("URL %q must specify a bucket and an object: \"gs://<bucket>/<object>\"", url)
		return
	}
	bucket = components[0]
	object = strings.Join(components[1:], "/")
	return
}

func storageClient(ctx context.Context, authOpts auth.Options) (*storage.Client, error) {
	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	tokenSource, err := authenticator.TokenSource()
	if err != nil {
		return nil, err
	}
	if err == auth.ErrLoginRequired {
		fmt.Fprintln(os.Stderr, "Login required: run `gsutil auth-login`.")
		os.Exit(1)
	} else if err != nil {
		return nil, err
	}
	return storage.NewClient(ctx, option.WithTokenSource(tokenSource))
}

func object(client *storage.Client, url string) (*storage.ObjectHandle, error) {
	bucketName, objectName, err := parseURL(url)
	if err != nil {
		return nil, err
	}
	return client.Bucket(bucketName).Object(objectName), nil
}
