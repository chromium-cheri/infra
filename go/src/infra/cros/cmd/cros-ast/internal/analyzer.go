// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internal

import (
	"infra/cros/cmd/cros-ast/internal/helpers"
	"log"
	"strings"
)

type TestAnalyzer struct {
	sk   *StateKeeper
	file *File

	testName string
	testInfo *TestInfo
}

type TestInfo struct {
	FunctionName string
	HardwareDeps []string
}

func NewTestAnalzer(sk *StateKeeper, testName string, test *File) *TestAnalyzer {
	return &TestAnalyzer{
		sk:       sk,
		file:     test,
		testName: testName,
		testInfo: &TestInfo{
			FunctionName: "",
			HardwareDeps: []string{},
		},
	}
}

func (ta *TestAnalyzer) Analyze() {

}

func (ta *TestAnalyzer) collectTestParams() {
	_, fileAST, err := ta.sk.Loader.GetAST(ta.file.Path)
	if err != nil {
		log.Fatal("Could not find file: ", ta.file.Path)
	}
	addTestCall := helpers.ExtractCallExprsFromFunc(
		helpers.ExtractFuncDeclsFromFile(fileAST)["init"],
	)["testing.AddTest"]

	paramsMap := helpers.ExtractParamsForAddTestAndAddFixture(addTestCall)
	testFuncName := helpers.ParseIdentityFromExpr(paramsMap["Func"]).ToString()
	testNameParts := strings.Split(ta.testName, ".")
	testNamePostFix := ""
	if testNameParts[len(testNameParts)-1] != testFuncName {
		testNamePostFix = testNameParts[len(testNameParts)-1]
	}
	if paramsArg, ok := paramsMap["Params"]; ok {
		for _, params := range helpers.ExtractTestingParams(paramsArg) {
			if name, ok := params["Name"]; ok {
				name_ := helpers.ParseIdentityFromExpr(name).ToString()
				ta.testInfo.FunctionName = name_
				if name_ == testNamePostFix {
					// Get stuff
				}
			} else if testNamePostFix == "" {
				// Get stuff
			}
		}
	}
}
