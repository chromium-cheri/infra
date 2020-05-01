// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package constants

// Global integer constants
const (
	DefaultPageSize int32 = 100
	MaxPageSize     int32 = 1000
)

// Global Constant Strings
const (
	NilEntity         string = "Invalid input - No Entity to add/update."
	EmptyID           string = "Invalid input - Entity ID is empty."
	EmptyName         string = "Invalid input - Entity Name is empty."
	InvalidCharacters string = "Invalid input - Entity ID must contain only 4-63 characters, ASCII letters, numbers, dash and underscore."
	InvalidPageSize   string = "Invalid input - PageSize should be non-negative."
	InvalidPageToken  string = "Invalid Page Token."
	AlreadyExists     string = "Entity already exists."
	NotFound          string = "Entity not found."
	InternalError     string = "Internal Server Error."
	MachineNameFormat string = "Invalid input - Entity Name pattern should be machines/{machine}."
	MachineCollection string = "machines"
	Separator         string = "/"
)
