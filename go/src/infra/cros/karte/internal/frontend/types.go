// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

// ActionKind is the kind of an action
const ActionKind = "ActionKind"

// ActionEntity is the datastore entity for actions.
type ActionEntity struct {
	_kind string `gae:"$kind,ActionKind"`
	ID    string `gae:"$id"`
	proto []byte `gae:"proto"`
}
