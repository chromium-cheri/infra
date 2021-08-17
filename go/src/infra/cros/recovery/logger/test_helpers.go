// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

type logCB = func(level string, format string, args []interface{})

// FakeLogger is an implementation of the logger interface
// that is suitable for use in tests. It records calls as
// necessary to support tests.
type fakeLogger struct {
	logCallback logCB
}

// NewFakeLogger creates a new logger that's suitable for
// use in tests.
func newFakeLogger(logCallback logCB) Logger {
	return &fakeLogger{
		logCallback: logCallback,
	}
}

func (l *fakeLogger) Debug(format string, args ...interface{}) {
	l.logCallback("debug", format, args)
}

func (l *fakeLogger) Info(format string, args ...interface{}) {
	l.logCallback("info", format, args)
}

func (l *fakeLogger) Warning(format string, args ...interface{}) {
	l.logCallback("warning", format, args)
}

func (l *fakeLogger) Error(format string, args ...interface{}) {
	l.logCallback("error", format, args)
}

func (l *fakeLogger) IndentLogging() {
	// Intentionally do nothing.
}

func (l *fakeLogger) DedentLogging() {
	// Intentionally do nothing.
}
