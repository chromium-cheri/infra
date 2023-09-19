// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This file contains a list of interfaces that our data clients want to implement.
package datastorage

import "context"

type IDataClient interface {
	Get(ctx context.Context, result interface{}, dataType string, keys ...interface{}) error
}
