// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package common implements common functionality for the Tricium service modules.
package common

import (
	"html/template"
	"net/http"

	"golang.org/x/net/context"

	"google.golang.org/appengine/log"
)

// Entity encapsulates a byte slice for storing in datastore.
type Entity struct {
	Value []byte
}

var baseTemplate = template.Must(template.ParseFiles("templates/base.html"))

// ShowBasePage executes the base page template.
// This is the service landing page showing navigation links, a form for
// Gerrit analysis requests, and a status message (provided as an argument).
func ShowBasePage(ctx context.Context, w http.ResponseWriter, m string) {
	u := map[string]interface{}{
		"StatusMsg": m,
	}
	if err := baseTemplate.Execute(w, u); err != nil {
		ReportServerError(ctx, w, err)
	}
}

// ReportServerError reports back a server error (http code 500).
func ReportServerError(ctx context.Context, w http.ResponseWriter, err error) {
	log.Errorf(ctx, "Error: %v", err)
	http.Error(w, "An internal server error occured. We are working on it ;)",
		http.StatusInternalServerError)
}
