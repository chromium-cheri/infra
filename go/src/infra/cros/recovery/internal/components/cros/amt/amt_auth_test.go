// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package amt

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDigestFormatBool(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		provided bool
		expected string
	}{
		{
			true,
			"true",
		},
		{
			false,
			"",
		},
	}
	for _, tt := range testCases {
		tt := tt
		t.Run(strconv.FormatBool(tt.provided), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, digestFormatBool(tt.provided))
		})
	}
}

func getTestResponse(algorithm string, qop string, userhash bool) string {
	fmtStr := `Digest realm="Digest:342EEFEAA60BACE47C5AEFD8A471EB4C", nonce="wk3WAUoBAAAAAAAAICeUA5ghsVCkDhfE", algorithm="%s", qop="%s", userhash="%t", stale="false"`
	return fmt.Sprintf(fmtStr, algorithm, qop, userhash)
}

func getTestAuthorization(da *digestAuthorization) string {
	fmtStr := `Digest username="%s", realm="Digest:342EEFEAA60BACE47C5AEFD8A471EB4C", nonce="wk3WAUoBAAAAAAAAICeUA5ghsVCkDhfE", uri="%s", response="%s", cnonce="%s"`
	retStr := fmt.Sprintf(fmtStr, da.username, da.uri, da.response, da.cnonce)
	if da.qop != "" {
		retStr += fmt.Sprintf(`, qop=%s`, da.qop)
	}
	retStr += fmt.Sprintf(`, nc=%08d`, da.nc)
	if da.userhash {
		retStr += fmt.Sprintf(`, userhash="%t"`, da.userhash)
	}
	return retStr
}

func TestStrongestQOP(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		testName    string
		providedQOP string
		expectedQOP string
	}{
		{
			"Default values",
			"",
			"",
		},
		{
			"Supports auth mode",
			"auth",
			"auth",
		},
		{
			"Supports integrity mode",
			"auth,auth-int, auth",
			"auth-int",
		},
	}
	for _, tt := range testCases {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			dr, err := parseDigestResponse(getTestResponse("md2", tt.providedQOP, false))
			assert.Nil(t, err, fmt.Sprintf("error calling parseDigestResponse: %q", err))
			assert.Equal(t, tt.expectedQOP, dr.strongestQOP())
		})
	}
}

func TestNewAuthorization(t *testing.T) {
	t.Parallel()
	successCases := []struct {
		testName         string
		providedAlg      string
		providedQop      string
		providedUserhash bool
		expectedUsername string
	}{
		{
			"Default values",
			"",
			"",
			false,
			"admin",
		},
		{
			"Authentication mode no userhash",
			"md5",
			"auth",
			false,
			"admin",
		},

		{
			"Integrity mode with userhash",
			"sha-256",
			"auth-int",
			true,
			// "admin" after hashing.
			"1cb8d2fbaba7e0655ac3b4c7c72f691108955db4b18398a1b8a3bae295edbf3e",
		},
	}
	for _, tt := range successCases {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			dr, err := parseDigestResponse(getTestResponse(tt.providedAlg, tt.providedQop, tt.providedUserhash))
			assert.Nil(t, err, fmt.Sprintf("error calling parseDigestResponse: %q", err))
			da, err := dr.newAuthorization(http.MethodPost, "https://192.168.231.123:16993", "admin", "P@ssword123", "\r\n\r\n", 00000001)
			assert.Nil(t, err, fmt.Sprintf("error calling newAuthorization: %q", err))
			// Make sure we are using the strongest QoP.
			assert.Equal(t, tt.providedQop, da.qop)
			// A value from the authorization header that is opaque to the client.
			assert.Equal(t, "wk3WAUoBAAAAAAAAICeUA5ghsVCkDhfE", da.nonce)
			// This will be either plaintext or hashed, depending on the value of userhash.
			assert.Equal(t, tt.expectedUsername, da.username)
			// Validate the String representation.
			assert.Equal(t, getTestAuthorization(da), da.String())
		})
	}
	failureCases := []struct {
		testName    string
		providedAlg string
		expectedErr string
	}{
		{
			"Unsupported algorithm",
			"sha-512",
			"AMT does not support SHA-512",
		},
		{
			"Unknown algorithm",
			"abc-123",
			// the format string contains a %q.
			"unknown algorithm: \"abc-123\"",
		},
	}
	for _, tt := range failureCases {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			dr, err := parseDigestResponse(getTestResponse(tt.providedAlg, "auth", false))
			assert.Nil(t, err, fmt.Sprintf("error calling parseDigestResponse: %q", err))
			_, err = dr.newAuthorization(http.MethodPost, "https://192.168.231.123:16993", "admin", "P@ssword123", "\r\n\r\n", 00000001)
			assert.ErrorContains(t, err, tt.expectedErr)
		})
	}
}
