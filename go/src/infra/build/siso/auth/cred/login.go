// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cred

import (
	"context"
)

// AuthLogin asks the user to login if necessary.
func AuthLogin(ctx context.Context) error {
	cred, err := New(ctx, true)
	if err != nil {
		return err
	}
	if err := cred.CheckToken(ctx); err != nil {
		return err
	}
	return nil
}
