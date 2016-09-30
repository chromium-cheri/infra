// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package common implements common functionality for the Tricium service modules.
package common

import (
	"html/template"
	"net/http"
	"time"

	"golang.org/x/net/context"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
)

// RunKind enum
type RunKind int

const (
	// TEST should be used for test runs.
	TEST RunKind = 1 + iota
	// LIVE should be used for all non-test requests.
	LIVE
)

var kinds = [...]string{
	"TEST",
	"LIVE",
}

func (kind RunKind) String() string {
	return kinds[kind-1]
}

// RunState enum
type RunState int

const (
	// RECEIVED means a run request has been received but not launched.
	RECEIVED RunState = 1 + iota
	// LAUNCHED means the workflow for a request has been launched.
	LAUNCHED
	// DONE means all nodes in the workflow of a request have completed.
	DONE
)

var states = [...]string{
	"RECEIVED",
	"LAUNCHED",
	"DONE",
}

func (state RunState) String() string {
	return states[state-1]
}

// Run represents a run of one or more analyses on a change.
type Run struct {
	ID       int64
	Received time.Time
	RunKind  RunKind
	RunState RunState
}

var basePage = template.Must(template.ParseFiles("templates/base.html"))
var resultsPage = template.Must(template.ParseFiles("templates/results.html"))

// ShowResultsPage executes the results page template
func ShowResultsPage(ctx context.Context, w http.ResponseWriter, runs []Run) {
	data := map[string]interface{}{
		"Runs": runs,
	}
	executeTemplate(ctx, resultsPage, w, data)
}

// ShowBasePage executes the base page template
func ShowBasePage(ctx context.Context, w http.ResponseWriter, d interface{}) {
	executeTemplate(ctx, basePage, w, d)
}

func executeTemplate(ctx context.Context, t *template.Template, w http.ResponseWriter, d interface{}) {
	if err := t.Execute(w, d); err != nil {
		ReportServerError(w)
		log.Errorf(ctx, "Error executing template: %v", err)
	}
}

// Counter is used for incrementing of the run ID.
type Counter struct {
	Count int64
}

// CreateNextRunID creates the next run ID to use by incrementing
// and internal counter in datastore.
func CreateNextRunID(r *http.Request) (int64, error) {
	ctx := appengine.NewContext(r)
	key := datastore.NewKey(ctx, "Counter", "RunCounter", 0, nil)
	counter := new(Counter)
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		err := datastore.Get(ctx, key, counter)
		if err != nil && err != datastore.ErrNoSuchEntity {
			return err
		}
		counter.Count++
		_, err = datastore.Put(ctx, key, counter)
		return err
	}, nil)
	return counter.Count, err
}

// ReportServerError reports back a server error (http code 500).
func ReportServerError(w http.ResponseWriter) {
	http.Error(w, "An internal server error occured. We are working on it.",
		http.StatusInternalServerError)
}
