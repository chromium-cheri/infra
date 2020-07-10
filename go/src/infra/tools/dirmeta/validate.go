// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmeta

import (
	"io/ioutil"
	"os"
	"path/filepath"

	"google.golang.org/protobuf/encoding/prototext"

	"go.chromium.org/luci/common/errors"

	dirmetapb "infra/tools/dirmeta/proto"
)

// ValidateFile returns a non-nil error if the metadata is invalid.
//
// The validation logic depends on the base filename.
// If it is DIR_METADATA, then it is treated a Metadata text proto.
// If it is an OWNERS file, then it is treated as the legacy OWNERS file.
// Otherwise the file is considered invlaid.
func ValidateFile(fileName string) error {
	base := filepath.Base(fileName)
	if base != Filename && base != "OWNERS" {
		return errors.Reason("unexpected base filename %q; expected DIR_METADATA or OWNERS", base).Err()
	}

	f, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer f.Close()

	if base == Filename {
		contents, err := ioutil.ReadAll(f)
		if err != nil {
			return err
		}
		return prototext.Unmarshal(contents, &dirmetapb.Metadata{})
	}

	_, err = parseOwners(f)
	return err
}
