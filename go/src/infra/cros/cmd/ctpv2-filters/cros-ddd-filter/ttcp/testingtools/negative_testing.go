// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testingtools

import (
	"testing"
)

type mockedTesting struct {
	TestFailed bool
	t          *testing.T
	testing.TB
}

func (m *mockedTesting) Fail() {
	m.TestFailed = true
}

func (m *mockedTesting) Errorf(format string, args ...interface{}) {
	m.Fail()
}

func (m *mockedTesting) Cleanup(func())            { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Error(args ...interface{}) { m.t.Fatal("Not implemented") }
func (m *mockedTesting) FailNow()                  { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Failed() bool {
	m.t.Fatal("Not implemented")
	return false
}
func (m *mockedTesting) Fatal(args ...interface{})                 { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Fatalf(format string, args ...interface{}) { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Helper()                                   { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Log(args ...interface{})                   { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Logf(format string, args ...interface{})   { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Name() string {
	m.t.Fatal("Not implemented")
	return ""
}
func (m *mockedTesting) Setenv(key, value string)                 { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Skip(args ...interface{})                 { m.t.Fatal("Not implemented") }
func (m *mockedTesting) SkipNow()                                 { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Skipf(format string, args ...interface{}) { m.t.Fatal("Not implemented") }
func (m *mockedTesting) Skipped() bool {
	m.t.Fatal("Not implemented")
	return false
}
func (m *mockedTesting) TempDir() string {
	m.t.Fatal("Not implemented")
	return ""
}
func (m *mockedTesting) private() { m.t.Fatal("Not implemented") }

// ExpectToFail wraps a section of test code and checks that signals a test
// failure. If the code signals an error via t.Fail or t.ErrorF it will be
// caught and the test t will not be marked as failed. If the code does not
// call t.Fail or t.ErrorF, ExpectedToFail will mark the test t as failed.
// Only the methods Fail and Errorf can be called from the test code.
func ExpectToFail(test func(t testing.TB), t *testing.T) {
	boxedTesting := mockedTesting{t: t}
	test(&boxedTesting)
	if !boxedTesting.TestFailed {
		t.Errorf("The test was expected to fail but did not.")
	}
}
