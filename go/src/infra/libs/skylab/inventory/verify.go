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

func checkEqual(got, want string) string {
	diff := difflib.UnifiedDiff{
		A:        difflib.SplitLines(got),
		B:        difflib.SplitLines(want),
		FromFile: "What we got from inventory file",
		ToFile:   "What we want",
		Context:  3,
	}
	diffText, _ := difflib.GetUnifiedDiffString(diff)
	return diffText
}

// Limit text with many lines to no more than lines specified.
func limitMaxLines(text string, maxNumberOfLines int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > maxNumberOfLines {
		text = strings.Join(lines[:maxNumberOfLines], "\n")
		text += "\n...And More...\n"
	}
	return text
}

// verifyLabInventoryLoadAndOrder verifies the lab inventory by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content as string and compare it with the original file
// content. If the original file is in order, they should be same.
func verifyLabInventoryLoadAndOrder(dataDir string) error {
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

	if diffText := checkEqual(string(b), labStr); diffText != "" {
		diffText = limitMaxLines(diffText, maxLinesOfDiff)
		return fmt.Errorf("%s is not in order:\n\n%s", fullPathName, diffText)
	}
	return nil
}

// verifyInfraInventoryLoadAndOrder verifies the infra inventory by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content as string and compare it with the original file
// content. If the original file is in order, they should be same.
func verifyInfraInventoryLoadAndOrder(dataDir string) error {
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
	if diffText := checkEqual(string(b), infraStr); diffText != "" {
		diffText = limitMaxLines(diffText, maxLinesOfDiff)
		return fmt.Errorf("%s is not in order:\n\n%s", fullPathName, diffText)
	}
	return nil
}

// VerifyLabInventory calls sub functions to verify lab inventory file, i.e.
// lab.textpb.
func VerifyLabInventory(dataDir string) error {
	return verifyLabInventoryLoadAndOrder(dataDir)
}

// VerifyInfraInventory calls sub functions to verify infra inventory file,
// i.e.  server_db.textpb.
func VerifyInfraInventory(dataDir string) error {
	return verifyInfraInventoryLoadAndOrder(dataDir)
}
