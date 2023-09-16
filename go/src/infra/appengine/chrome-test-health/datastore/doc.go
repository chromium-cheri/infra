// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package `datastore` contains clients which are
// essentially wrappers over google cloud datastore.
// This package ensures that we isolate talking to datastore
// from the business logic. This isolation will help in better unit testing
// as well as a single place to change datastore talking implementation
// as opposed to directly changing the business logic.
package datastore
