// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dirmd

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/encoding/prototext"

	dirmdpb "infra/tools/dirmd/proto"
)

// TODO(crbug.com/1505875) - Remove this once migration is complete.

var emptyMD = &dirmdpb.Metadata{}
var emptyMonorail = &dirmdpb.Monorail{}

// MigrateMetadata migrates Monorail Component to a Buganizer Component ID.
func MigrateMetadata(dir string, cM map[string]int64) error {
	md, err := ReadMetadata(dir, true)
	if err != nil {
		return err
	}

	if ok := applyBuganizerID(md, cM); ok {
		// Write the updated metadata if it has been updated with Buganizer
		// information.
		if err = writeMD(filepath.Join(dir, Filename), md); err != nil {
			return err
		}
	}

	return nil
}

// applyBuganizerID applies a Buganizer ComponentID to the metadata if the
// Monorail component is mapped to an ID in the provided mapping.
func applyBuganizerID(md *dirmdpb.Metadata, cM map[string]int64) bool {
	if md == nil {
		return false
	}
	// Skip if DIR_METADATA already has a Buganizer component defined.
	if md.Buganizer != nil || md.BuganizerPublic != nil {
		return false
	}
	// Skip if Monorail/Component metadata undefined.
	if md.Monorail == nil || md.Monorail.Component == "" {
		return false
	}

	// Lower case the component
	mC := strings.ToLower(md.Monorail.Component)
	val, ok := cM[mC]
	if !ok {
		// There are a handful of Monorail components listed in DIR_METADATA
		// that are non existent in both Monorail and the actual mapping.
		fmt.Printf("[ERROR] %s is missing from mapping.\n", md.Monorail.Component)
		return false
	}
	md.Buganizer = &dirmdpb.Buganizer{
		ComponentId: val,
	}

	return true
}

// writeMD wries themetadata to the path.
func writeMD(path string, md *dirmdpb.Metadata) error {
	return ioutil.WriteFile(path, []byte(prototext.Format(md)), 0644)
}
