// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package finders

import (
	"context"
	"log"

	"infra/cros/cmd/ctpv2-filters/test-finder/common"

	"go.chromium.org/chromiumos/config/go/test/api"

	finder "go.chromium.org/chromiumos/test/util/finder"
)

var G3MoblyFinderType = common.FinderHarness("G3Mobly")

type G3MoblyFinder struct {
	*common.AbstractFinder
}

func (ex *G3MoblyFinder) FindTestsAB() (*api.InternalTestplan, error) {
	src := getSourceData()
	metadata := translateSrcToMetadata(src)
	matchingTests := matchTests(metadata, ex.Testplan)
	ctpTestCases := translateTC(matchingTests)
	ex.Testplan.TestCases = append(ex.Testplan.TestCases, ctpTestCases...)
	return ex.Testplan, nil
}

func NewG3MoblyFinder(ctx context.Context, req *api.InternalTestplan, log *log.Logger) *G3MoblyFinder {
	absExec := common.NewAbstractFinder(ctx, req, G3MoblyFinderType, log)
	return &G3MoblyFinder{AbstractFinder: absExec}
}

func getSourceData() []byte {
	return nil
}

func translateSrcToMetadata(src []byte) []*api.TestCaseMetadata {
	return nil
}

func matchTests(metadata []*api.TestCaseMetadata, req *api.InternalTestplan) []*api.TestCaseMetadata {
	testSuites := testSuiteFromTestplan(req)
	finder.MatchedTestsForSuites(metadata, testSuites)
	return nil
}

func translateTC(matchingTests []*api.TestCaseMetadata) []*api.CTPTestCase {
	return nil
}

func testSuiteFromTestplan(req *api.InternalTestplan) []*api.TestSuite {
	return nil
}
