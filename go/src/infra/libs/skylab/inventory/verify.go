// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/pmezard/go-difflib/difflib"

	"go.chromium.org/luci/common/errors"
)

const maxLinesOfDiff = 100

func checkOrder(filename, fileContent, expected string) error {
	diff := difflib.UnifiedDiff{
		A:        difflib.SplitLines(fileContent),
		B:        difflib.SplitLines(expected),
		FromFile: filename,
		ToFile:   "Expected",
		Context:  3,
	}
	diffText, _ := difflib.GetUnifiedDiffString(diff)
	if diffText != "" {
		// Limit the max number of lines of output.
		diffLines := strings.Split(diffText, "\n")
		if len(diffLines) > maxLinesOfDiff {
			diffText = strings.Join(diffLines[:maxLinesOfDiff], "\n")
			diffText += "\n...And More...\n"
		}

		return fmt.Errorf("%s is not in order:\n\n%s", filename, diffText)
	}
	return nil
}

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

	return checkOrder(fullPathName, string(b), labStr)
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
	return checkOrder(fullPathName, string(b), infraStr)
}
