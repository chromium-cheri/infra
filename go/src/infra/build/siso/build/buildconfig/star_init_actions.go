// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildconfig

import (
	"infra/build/siso/datamodel"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// starInitActions returns actions, which contains:
//
//	Metadata(key, value): sets key=value in Metadata by Starlark config.
func starInitActions(metadata datamodel.Metadata) starlark.Value {
	receiver := starMDReceiver{Metadata: metadata}
	return starlarkstruct.FromStringDict(starlark.String("actions"), map[string]starlark.Value{
		"metadata": starlark.NewBuiltin("metadata", starActionsMetadata).BindReceiver(receiver),
	})
}
