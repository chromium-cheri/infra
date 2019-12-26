// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command qscheduler-swarming implements a qscheduler server process for GKE
// environment.
package main

import (
	"context"
	"testing"
)

func Test_logSnapshot(t *testing.T) {
	type args struct {
		ctx    context.Context
		poolID string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := logSnapshot(tt.args.ctx, tt.args.poolID); (err != nil) != tt.wantErr {
				t.Errorf("logSnapshot() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
