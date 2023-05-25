// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package models

type Pair[T, U any] struct {
	First  T
	Second U
}
