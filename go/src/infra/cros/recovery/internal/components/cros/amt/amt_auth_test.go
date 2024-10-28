// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package amt

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDigestFormatBool(t *testing.T) {
	t.Parallel()
	context.Background()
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

func getAuthHeader(qop string) string {
	fmtStr := `Digest realm="Digest:342EEFEAA60BACE47C5AEFD8A471EB4C", nonce="wk3WAUoBAAAAAAAAICeUA5ghsVCkDhfE", qop="%s", stale="false"`
	return fmt.Sprintf(fmtStr, qop)
}

func TestNewAuthorization(t *testing.T) {
	uri := "https://192.168.231.123:16993"
	// There is no need to test different requests.
	request := createReadAMTPowerStateRequest(uri)

	t.Parallel()
	context.Background()
	testCases := []struct {
		providedQop string
	}{
		{
			"auth",
		},

		{
			"auth-int",
		},
	}
	for _, tt := range testCases {
		tt := tt
		t.Run("valid", func(t *testing.T) {
			t.Parallel()
			dr, err := parseDigestResponse(getAuthHeader(tt.providedQop))
			assert.Nil(t, err, fmt.Sprintf("error calling parseDigestResponse: %q", err))
			da, err := dr.newAuthorization(http.MethodPost, uri, "admin", "P@ssword123", request, 00000001)
			assert.Nil(t, err, fmt.Sprintf("error calling newAuthorization: %q", err))
			assert.Equal(t, da.qop, tt.providedQop)
		})
	}
}
