// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package core

import (
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"strings"

	"google.golang.org/protobuf/proto"
)

var (
	ErrUnknownDerivationKind = errors.New("unknown derivation kind")
)

func GetDerivationID(drv *Derivation) (id string, err error) {
	b := []byte(drv.FixedOutput)
	if len(b) == 0 {
		if b, err = proto.Marshal(drv); err != nil {
			return
		}
	}

	h := sha256.New()
	if _, err = h.Write(b); err != nil {
		return
	}

	// We want to keep the hash as short as possible to avoid reaching the path
	// length limit on windows.
	// Using base32 instead of base64 because filesystem is not promised to be
	// case-sensitive.
	enc := base32.HexEncoding.WithPadding(base32.NoPadding)
	id = strings.ToLower(enc.EncodeToString(h.Sum(nil)[:16]))
	return
}
