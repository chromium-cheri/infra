// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logdog

import (
	"context"
	"testing"

	"go.chromium.org/luci/logdog/common/types"
	"go.chromium.org/luci/lucictx"
)

func TestOpenLogDogWriterSmokeTest(t *testing.T) {
	t.Parallel()
	var err error

	ctx := context.Background()
	ctx = lucictx.SetLocalAuth(ctx, &lucictx.LocalAuth{
		DefaultAccountId: "some",
		Accounts: []*lucictx.LocalAuthAccount{
			&lucictx.LocalAuthAccount{
				Id: "some",
			},
		},
	})
	ctx, err = lucictx.SwitchLocalAccount(ctx, "some")
	if err != nil {
		t.Errorf("failed to set up fake auth: %s", err)
	}

	writer, err := OpenLogDogWriter(
		ctx,
		(&types.StreamAddr{
			Host:    "a",
			Project: "b",
			Path:    "prefix/+/name",
		}).String(),
	)
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if _, err := writer.Write([]byte("71335281-1d30-4016-9847-73c21fbca05a")); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if err := writer.Close(); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
}
