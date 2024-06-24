// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scheduke

import (
	"testing"

	"infra/libs/fleet/scheduling/api"
)

func Test_isDev(t *testing.T) {
	tests := []struct {
		name     string
		envEnum  api.Environment
		wantBool bool
	}{
		{
			name:     "false; production",
			envEnum:  api.Environment_ENV_PRODUCTION,
			wantBool: false,
		},
		{
			name:     "true; is dev",
			envEnum:  api.Environment_ENV_STAGING,
			wantBool: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotBool := isDev(tt.envEnum)
			if gotBool != tt.wantBool {
				t.Errorf("isDev() gotBool = %v, wantBool %v", gotBool, tt.wantBool)
			}
		})
	}
}
