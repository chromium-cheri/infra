// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package finders contains the implementations of the abstract finder interface.
package finders

/*
import (
	"context"
	"fmt"
	"log"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/ctpv2-filters/test-finder/common"
)

// intentionally commented out. Useful for debugging E2E on real artifacts, but not suited for a real unittest.
func TestFetchAndroidBuildMoblyTests(t *testing.T) {
	internalTestPlan := &api.InternalTestplan{
		SuiteInfo: common.GenerateSuiteInfo(),
	}
	tests, err := matchTestsforAndroidBuildMobly(context.Background(), internalTestPlan, log.Default())
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(tests)

	t.Fatalf("intentionalFail")
}
*/
