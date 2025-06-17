// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"math"
	"testing"
)

func TestStringification(t *testing.T) {
	for _, tc := range []struct {
		name             string
		input            Value
		expected         string
		expectedQuoted   string
		expectedStarlark string
	}{
		{
			name:             "boolean_false",
			input:            &BooleanValue{value: false},
			expected:         "false",
			expectedQuoted:   "false",
			expectedStarlark: "False",
		},
		{
			name:             "boolean_true",
			input:            &BooleanValue{value: true},
			expected:         "true",
			expectedQuoted:   "true",
			expectedStarlark: "True",
		},
		{
			name:             "integer",
			input:            &IntegerValue{value: math.MaxInt32 + 1},
			expected:         "2147483648",
			expectedQuoted:   "2147483648",
			expectedStarlark: "2147483648",
		},
		{
			name: "newlines",
			input: &StringValue{value: `foo
bar`},
			expected: `foo
bar`,
			expectedQuoted: `"foo
bar"`,
			// Starlark will quote special characters like newlines, unlike GN.
			expectedStarlark: `"foo\nbar"`,
		},
		{
			// Test copied from GN, don't use ` to quote string so that we can see it's identical.
			name:           "string",
			input:          &StringValue{value: "hi\" $me\\you\\$\\\""},
			expected:       "hi\" $me\\you\\$\\\"",
			expectedQuoted: "\"hi\\\" \\$me\\you\\\\\\$\\\\\\\"\"",
			// Starlark-quoted strings should not escape $ characters.
			expectedStarlark: `"hi\" $me\\you\\$\\\""`,
		},
		{
			// Test copied from GN, don't use ` to quote string so that we can see it's identical.
			name:           "crbug.com/470217",
			input:          &StringValue{value: "\\foo\\\\bar\\"},
			expected:       "\\foo\\\\bar\\",
			expectedQuoted: "\"\\foo\\\\\\bar\\\\\"",
			// Starlark string quoting behavior differs from GN here.
			expectedStarlark: "\"\\\\foo\\\\\\\\bar\\\\\"",
		},
		{
			// Test copied from GN.
			name: "list",
			input: &ListValue{
				List: []Value{
					&StringValue{value: `hi"me`},
					&BooleanValue{value: true},
					&BooleanValue{value: false},
					&IntegerValue{value: 42},
				},
			},
			// Printing lists always causes embedded strings to be quoted (ignoring the
			// quote flag), or else they wouldn't make much sense.
			expected:       `["hi\"me", true, false, 42]`,
			expectedQuoted: `["hi\"me", true, false, 42]`,
			// We don't stringify GN lists in Starlark currently.
			expectedStarlark: "<gnlist>",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.input.ToString(false)
			if got != tc.expected {
				t.Errorf("ToString(false) = %s, want %s", got, tc.expected)
			}

			got = tc.input.ToString(true)
			if got != tc.expectedQuoted {
				t.Errorf("ToString(true) = %s, want %s", got, tc.expectedQuoted)
			}

			got = tc.input.String()
			if got != tc.expectedStarlark {
				t.Errorf("String() = %s, want %s", got, tc.expectedStarlark)
			}
		})
	}
}
