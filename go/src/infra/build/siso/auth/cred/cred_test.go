// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cred_test

import (
	"context"
	"testing"

	"infra/build/siso/auth/cred"
)

func isEmptyCred(c cred.Cred) bool {
	copts := c.ClientOptions()
	if copts == nil || len(copts) == 0 {
		return true
	}
	dopts := c.GRPCDialOptions()
	if dopts == nil || len(dopts) == 0 {
		return true
	}
	return false
}

func TestNew(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	name := "access_token: foo"
	c, err := cred.New(ctx, name)
	if err != nil {
		t.Fatalf("New(%s)=_, %v; want nil instead of error", name, err)
	}
	if isEmptyCred(c) {
		t.Fatalf("New(%s)=%v, _; want non empty Cred", name, c)
	}
	copts := c.ClientOptions()
	if copts == nil || len(copts) == 0 {
		t.Errorf("c.ClientOptions()=%v; want non empty client options", copts)
	}
	dopts := c.GRPCDialOptions()
	if dopts == nil || len(dopts) == 0 {
		t.Errorf("c.GRPCDialOptions()=%v; want non empty client options", dopts)
	}

	// TODO(b/267409605): The following test case fails for missing `~/.config/gcloud/credentials`
	// name = "gcloud: foo"
	// c, err = cred.New(ctx, name)

	name = "application_default"
	c, err = cred.New(ctx, name)
	if err != nil {
		t.Errorf("New(%s)=_, %v; want nil instead of error", name, err)
	}
	dopts = c.GRPCDialOptions()
	if dopts == nil || len(dopts) == 0 {
		t.Errorf("c.GRPCDialOptions()=%v; want non empty client options", dopts)
	}

	name = ""
	c, err = cred.New(ctx, name)
	if err != nil {
		t.Errorf("New(%s)=_, %v; want nil instead of error", name, err)
	}
	dopts = c.GRPCDialOptions()
	if dopts == nil || len(dopts) == 0 {
		t.Errorf("c.GRPCDialOptions()=%v; want non empty client options", dopts)
	}

	name = "none"
	_, err = cred.New(ctx, name)
	if err != nil {
		t.Errorf("New(%s)=_, %v; want nil instead of error", name, err)
	}

	name = "invalid"
	_, err = cred.New(ctx, name)
	if err == nil {
		t.Errorf("New(%s)=_, nil; want an error", name)
	}
}
