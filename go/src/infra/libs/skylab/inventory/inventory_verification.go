// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"crypto/md5"
	"io/ioutil"
	"path/filepath"
)

func verifyFileContentByHash(dataDir, fileName string, expectHash [16]byte) (bool, error) {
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
// one of origin file to ensure there is no changes, i.e. the file is in order.
func VerifyLabInventoryOrder(dataDir string) (bool, error) {
	lab, err := LoadLab(dataDir)
	if err != nil {
		return false, err
	}
	labStr, err := WriteLabToString(lab)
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
// one of origin file to ensure there is no changes, i.e. the file is in order.
func VerifyInfraInventoryOrder(dataDir string) (bool, error) {
	infra, err := LoadInfrastructure(dataDir)
	if err != nil {
		return false, err
	}
	infraStr, err := WriteInfrastructureToString(infra)
	if err != nil {
		return false, err
	}
	newHash := md5.Sum([]byte(infraStr))
	return verifyFileContentByHash(dataDir, InfraFilename, newHash)
}
