// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models

import (
	"strings"
	"time"
)

// Repository is a document in datastore
type Repository struct {
	// format: {host}/{repository}
	ID              string `gae:"$id"`
	FullScanLastRun time.Time
	FullScanLock    time.Time
}

// GetHost returns host, extracted from ID. It returns empty string if cannot be
// extracted.
func (r *Repository) GetHost() string {
	idx := strings.Index(r.ID, "/")
	if idx == -1 {
		return ""
	}
	return r.ID[:idx]
}

// GetRepository returns repository name, extracted from ID. It returns empty
// string if cannot be extracted.
func (r *Repository) GetRepository() string {
	idx := strings.Index(r.ID, "/")
	if idx == -1 {
		return ""
	}
	return r.ID[idx+1:]
}
