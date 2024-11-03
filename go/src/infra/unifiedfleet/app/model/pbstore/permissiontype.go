// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate stringer -type PermissionType

package pbstore

type PermissionType int

const (
	ReadPermission PermissionType = iota
	WritePermission

	// FilterPermission defaults to ReadPermission, if specified.
	//
	// See the documentation on PBStore.Filter for details of how this interacts
	// with ReadPermission.
	FilterPermission

	// CreatePermission defaults to WritePermission, if specified.
	CreatePermission

	// UpdatePermission, by default, is a hybrid permission of
	// ReadPermission+WritePermission.
	UpdatePermission

	// DeletePermission defaults to WritePermission.
	DeletePermission

	// RemovePermission, by default, is DeletePermission, and if DeletePermission
	// is empty, it is a hybrid permission of ReadPermission+WritePermission.
	RemovePermission
)

func (p PermissionType) Valid() bool {
	return p >= ReadPermission && p <= RemovePermission
}
