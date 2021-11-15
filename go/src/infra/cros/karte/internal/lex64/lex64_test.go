// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lex64

import (
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestAlphabet checks that the alphabet is in lexicographic order.
func TestAlphabet(t *testing.T) {
	t.Parallel()

	chars := strings.Split(alphabet, "")
	sort.Strings(chars)
	sortedAlphabet := strings.Join(chars, "")

	if diff := cmp.Diff(sortedAlphabet, alphabet); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}

// TestEncodeAndDecode tests that encoding and decoding work and roundtrip as expected.
func TestEncodeAndDecode(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  string
	}{
		{
			name: "F1F2F3",
			in:   "\xF1\xF2\xF3",
			out:  "wUAn",
		},
		{
			name: "empty string",
			in:   "",
			out:  "",
		},
		{
			name: "single char",
			in:   "\x00",
			out:  "00--",
		},
		{
			name: "random string",
			in:   "\x67\x9a\x5c\x48\xbe\x97\x27\x75\xdf\x6a",
			out:  "OtdRHAuM9rMUPV--",
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := []byte(tt.in)
			actual, err := Encode(in)
			if err != nil {
				t.Errorf("unexpected error for subtest %q: %s", tt.name, err)
			}
			expected := tt.out

			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff for subtest %q (-want +got): %s", tt.name, diff)
			}

			roundTrip, err := Decode(actual)
			if err != nil {
				t.Errorf("unexpected error for subtest %q: %s", tt.name, err)
			}
			if diff := cmp.Diff(
				hex.EncodeToString(in),
				hex.EncodeToString(roundTrip),
			); diff != "" {
				t.Errorf("unexpected diff for subtest %q (-want +got): %s", tt.name, diff)
			}
		})
	}
}

// A ComparisonTestCase is a collection of two strings with a descriptive name.
// These two strings will be compared as strings, and then also compared once encoded.
type comparisonTestCase struct {
	name string
	a    string
	b    string
}

// TestPreservationOfComparisonOrder tests that lexicographic encoding preserves comparison order.
func TestPreservationOfComparisonOrder(t *testing.T) {
	t.Parallel()

	strings := []string{
		"",
		"a",
		"aa",
		"aaa",
		"b",
		"\xEF",
		"\x00",
		"\x00\x00",
		"\xEf\xEF",
		"\x01",
		"\x01\x02",
		"\x67\x9a\x5c\x48\xbe\x97\x27\x75\xdf\x6a",
		"\x67\x9a\x5c\x48\xbe\x97\x27\x75\xdf\x6a\x00",
		"\x67\x9a\x5c\x48\xbe\x97\x27\x75\xdf\x6a\x00\x07",
		"\x67\x9a\x5c\x00\xbe\x97\x27\x75\xdf\x6a\x00\x07",
	}

	var cases []comparisonTestCase

	for i, a := range strings {
		for _, b := range strings[i:] {
			cases = append(cases, comparisonTestCase{
				name: fmt.Sprintf("%q vs %q", a, b),
				a:    a,
				b:    b,
			})
		}
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			aEncoded, err := Encode([]byte(tt.a))
			if err != nil {
				t.Errorf("unexpected error while encoding a: %s", err)
			}
			bEncoded, err := Encode([]byte(tt.b))
			if err != nil {
				t.Errorf("unexpected error while decoding a: %s", err)
			}

			expectedCmp := cmpString(tt.a, tt.b)
			actualCmp := cmpString(aEncoded, bEncoded)

			if diff := cmp.Diff(expectedCmp, actualCmp); diff != "" {
				t.Errorf("unexpected diff comparing %q and %q (-want +got): %s", hex.EncodeToString([]byte(tt.a)), hex.EncodeToString([]byte(tt.b)), diff)
			}
		})
	}
}

// CmpString compares two strings and returns +1, 0, or -1.
func cmpString(a string, b string) int {
	if a == b {
		return 0
	}
	if a > b {
		return +1
	}
	return -1
}

// CmpString compares two sequences of bytes and returns +1, 0, or -1.
func cmpBytes(a []byte, b []byte) int {
	return cmpString(string(a), string(b))
}
