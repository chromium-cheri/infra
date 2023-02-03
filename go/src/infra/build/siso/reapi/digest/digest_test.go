// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package digest_test

import (
	"testing"

	"infra/build/siso/reapi/digest"
)

func TestDigest(t *testing.T) {
	// Regular cases
	b := []byte{1, 2, 3}
	d := digest.NewFromBlob(b)

	wantStr := "039058c6f2c0cb492c533b0a4d14ef77cc0f78abccced5287d84a1a2011cfb81/3"
	if d.String() != wantStr {
		t.Errorf("NewFromBlob(%v).String() = %s, want %s", b, d.String(), wantStr)
	}

	p := d.Proto()
	if p == nil {
		t.Errorf("NewFromBlob(%v).Proto() = nil, want a Digest proto", b)
	}

	dFromProto := digest.FromProto(p)
	if dFromProto != d {
		t.Errorf("FromProto(%v) = %v, want %v", p, dFromProto, d)
	}

	// From nil proto
	nild := digest.FromProto(nil)
	if nild.IsZero() != true {
		t.Errorf("FromProto(nil).IsZero() = false, want true")
	}

	// Empty digest
	empty := digest.NewFromBlob([]byte{})
	if empty.SizeBytes != 0 {
		t.Errorf("NewFromBlob([]byte{}).SizeBytes = %v, want 0", empty.SizeBytes)
	}
	if empty.IsZero() {
		t.Errorf("NewFromBlob([]byte{}).IsZero() = true, want false")
	}

}
