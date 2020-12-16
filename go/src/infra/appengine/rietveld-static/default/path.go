// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main
// Copyright 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import (
	"io"
	"context"
	"errors"
	"net/http"
	pathlib "path"
	"regexp"
	"strconv"
	"strings"

	"cloud.google.com/go/storage"
	"google.golang.org/appengine"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/user"
)


const rietveldBucket = "chromiumcodereview"
var issueUrlRe = regexp.MustCompile(`^/\d+/?$`)

type Attrs struct {
	Private bool
	StatusCode int
	ContentType string
}


func init() {
	http.Handle("/", http.HandlerFunc(pathHandler))
}

// pathHandler handles /<path> to access gs://chrome-goma-log/<path>.
func pathHandler(w http.ResponseWriter, req *http.Request) {
	ctx := appengine.NewContext(req)

	path := normalizePath(req.URL.Path)

	client, err := storage.NewClient(ctx)
	if err != nil {
		log.Errorf(ctx, "failed to create storage client: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	obj := client.Bucket(rietveldBucket).Object(path)

	attrs, err := fetchAttrs(ctx, obj)
	if err != nil {
		log.Errorf(ctx, "failed to fetch attributes for %s: %v", path, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if attrs.Private {
		user := user.Current(ctx)
		if user == nil {
			http.Error(w, "Login required", http.StatusUnauthorized)
			return
		}
		if !strings.HasSuffix(user.Email, "@google.com") && !strings.HasSuffix(user.Email, "@chromium.org") {
			http.Error(w, "Unauthorized to access", http.StatusUnauthorized)
			return
		}
	}

	reader, err := obj.NewReader(ctx)
	if err != nil {
		log.Errorf(ctx, "failed to fetch %s: %v", path, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer reader.Close()

	w.WriteHeader(attrs.StatusCode)
	w.Header().Set("Content-Type", attrs.ContentType)

	_, err = io.Copy(w, reader)
	if err != nil {
		log.Errorf(ctx, "failed to copy %s: %v", path, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func normalizePath(path string) string {
	if m := issueUrlRe.FindString(path); len(m) != 0 {
		return pathlib.Join(path, "index.html")
	}
	return path
}

func fetchAttrs(ctx context.Context, obj *storage.ObjectHandle) (*Attrs, error) {
	attrs, err := obj.Attrs(ctx)
	if err != nil {
		return nil, err
	}

	private, ok := attrs.Metadata["Rietveld-Private"]
	if !ok {
		return nil, errors.New("Hello")
	}

  statusCodeStr, ok := attrs.Metadata["Status-Code"]
	if !ok {
		return nil, errors.New("Hello")
	}
	statusCode, err := strconv.Atoi(statusCodeStr)
	if err != nil {
		return nil, errors.New("foo")
	}

	return &Attrs {
		Private: private == "True",
		StatusCode: statusCode,
		ContentType: attrs.ContentType,
	}, nil
}
