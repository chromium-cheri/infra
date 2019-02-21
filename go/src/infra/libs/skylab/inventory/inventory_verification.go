// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"crypto/md5"
	"io/ioutil"
	"path/filepath"
)

func loadInventoryAsString(dataDir string, loadFunc func(string),
	writeFunc func(string)) (string, error) {
	inv, err := loadFunc(dataDir)
	if err != nil {
		return nil, err
	}
	invStr, err := writeFunc(inv)
	if err != nil {
		return nil, err
	}
	return invStr
}

func verifyFileContentByHash(dataDir string, fileName string,
	expectHash string) (bool, error) {
	b, err := ioutil.ReadFile(filepath.Join(dataDir, fileName))
	if err != nil {
		return false, err
	}
	newHash := md5.Sum(b)

	return newHash == expectHash, nil
}

// VerifyLabInventoryOrder verifies the lab inventory file, i.e. lab.textpb by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content to somewhere and compare the hash value with the
// the one of origin file to ensure there is no changes, i.e. the file is in
// order.
func VerifyLabInventoryOrder(dataDir string) (bool, error) {
	labStr, err := loadInventoryAsString(dataDir, LoadLab, WriteLabToString)
	if err != nil {
		return false, err
	}
	newHash := md5.Sum([]byte(labStr))
	return verifyFileContentByHash(dataDir, LabFilename, newHash)
}

// VerifyInfraInventoryOrder verifies the server infrastructure inventory file,
// i.e. server_db.textpb by:
// 1. It loads and unmarshals the file to check errors.
// 2. It writes the content to somewhere and compare the hash value with the
// the one of origin file to ensure there is no changes, i.e. the file is in
// order.
func VerifyInfraInventoryOrder(dataDir string) (bool, error) {
	infraStr, err := loadInventoryAsString(dataDir, LoadLab, WriteLabToString)
	if err != nil {
		return false, err
	}
	newHash := md5.Sum([]byte(infraStr))
	return verifyFileContentByHash(dataDir, InfraFilename, newHash)
}
