// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/kr/pretty"

	"go.chromium.org/luci/common/errors"
)

const unorderedErrorMsg = `%s is not in order:

The number(s) shown is 0-based line index.
%s`

// VerifyLabInventoryLoadAndOrder verifies the lab inventory file, i.e.
// lab.textpb by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content as string and compare it with the original file
// content. If the original file is in order, they should be same.
func VerifyLabInventoryLoadAndOrder(dataDir string) error {
	fullPathName := filepath.Join(dataDir, labFilename)
	b, err := ioutil.ReadFile(fullPathName)
	if err != nil {
		return errors.Annotate(err, "load lab inventory %s", dataDir).Err()
	}
	lab := Lab{}
	if err := LoadLabFromString(string(b), &lab); err != nil {
		return errors.Annotate(err, "load lab inventory %s", dataDir).Err()
	}
	labStr, err := WriteLabToString(&lab)
	if err != nil {
		return err
	}
	wantLines := strings.Split(labStr, "\n")
	gotLines := strings.Split(string(b), "\n")
	if diff := pretty.Diff(gotLines, wantLines); len(diff) > 0 {
		return fmt.Errorf(unorderedErrorMsg, fullPathName, strings.Join(diff, "\n"))
	}
	return nil
}

// VerifyInfraInventoryLoadAndOrder verifies the infra inventory file, i.e.
// server_db.textpb by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content as string and compare it with the original file
// content. If the original file is in order, they should be same.
func VerifyInfraInventoryLoadAndOrder(dataDir string) error {
	fullPathName := filepath.Join(dataDir, infraFilename)
	b, err := ioutil.ReadFile(fullPathName)
	if err != nil {
		return errors.Annotate(err, "load infrastructure inventory %s", dataDir).Err()
	}
	infrastructure := Infrastructure{}
	if err := LoadInfrastructureFromString(string(b), &infrastructure); err != nil {
		return errors.Annotate(err, "load infrastructure inventory %s", dataDir).Err()
	}
	infraStr, err := WriteInfrastructureToString(&infrastructure)
	if err != nil {
		return err
	}
	wantLines := strings.Split(infraStr, "\n")
	gotLines := strings.Split(string(b), "\n")
	if diff := pretty.Diff(gotLines, wantLines); len(diff) > 0 {
		return fmt.Errorf(unorderedErrorMsg, fullPathName, strings.Join(diff, "\n"))
	}
	return nil
}
