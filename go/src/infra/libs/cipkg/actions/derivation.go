// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package actions

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"

	"infra/libs/cipkg/actions/internal"

	"google.golang.org/protobuf/proto"
)

type Derivation struct {
	id  string
	raw *internal.Derivation
}

func newDerivation(raw *internal.Derivation) Derivation {
	b, err := proto.Marshal(raw)
	if err != nil {
		panic(err)
	}

	h := sha256.New()
	if _, err := h.Write(b); err != nil {
		panic(err)
	}

	// We want to keep the hash as short as possible to avoid reaching the path
	// length limit on windows.
	// Using base32 instead of base64 because filesystem is not promised to be
	// case-sensitive.
	enc := base32.HexEncoding.WithPadding(base32.NoPadding)
	id := strings.ToLower(enc.EncodeToString(h.Sum(nil)[:16]))

	return Derivation{
		id:  id,
		raw: raw,
	}
}

func (d Derivation) ID() string {
	return d.id
}

func (d Derivation) String() string {
	return d.raw.String()
}
