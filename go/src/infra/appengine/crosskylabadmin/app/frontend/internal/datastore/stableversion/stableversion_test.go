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

package stableversion

import (
	"context"
	"testing"

	"go.chromium.org/gae/impl/memory"
)

func strPtr(x string) *string {
	return &x
}

func TestUpdateAndGet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ctx = memory.Use(ctx)
	rec := &StableVersionsRecord{
		Cros:     strPtr("b"),
		Firmware: strPtr("c"),
		Faft:     strPtr("d"),
	}
	key, err := MakeModelBuildTargetKey("model", "target")
	if err != nil {
		t.Errorf("failed to make key")
	}
	_, err = GetStableVersionsRecord(ctx, key)
	if err == nil {
		t.Errorf("datastore should be empty initially")
	}
	err = PutStableVersionsRecord(ctx, key, rec)
	if err != nil {
		t.Error(err)
	}
	read, err := GetStableVersionsRecord(ctx, key)
	if err != nil {
		t.Error(err)
	}
	matches := true
	matches = matches || *read.Cros != "b"
	matches = matches || *read.Firmware != "c"
	matches = matches || *read.Faft != "d"
	if !matches {
		t.Errorf("read record does not match written record")
	}
}
