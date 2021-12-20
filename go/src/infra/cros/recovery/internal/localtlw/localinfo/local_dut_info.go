// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package localinfo

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"
)

// Store holds a DUT's localDUTState and dut host name.
type store struct {
	LocalDUTState *localDUTState
	dutHostname   string
}

// Update writes the localDUTState back to disk.
func (s *store) Write() error {
	if s == nil {
		return nil
	}
	data, err := s.LocalDUTState.marshal()
	if err != nil {
		return errors.Annotate(err, "update").Err()
	}
	filePathForDut, err := localDUTInfoFilePath(s.dutHostname)
	if err != nil {
		return errors.Annotate(err, "update").Err()
	}
	// Write DUT state into a local file named by DUT's hostname.
	if err := ioutil.WriteFile(filePathForDut, data, 0666); err != nil {
		return errors.Annotate(err, "update").Err()
	}
	return nil
}

// ReadStore loads the store for the DUT.
func ReadStore(dutHostname string) (*store, error) {
	s := store{LocalDUTState: &localDUTState{}, dutHostname: dutHostname}
	if err := s.retrieveLocalState(); err != nil {
		return nil, errors.Annotate(err, "read store").Err()
	}
	return &s, nil
}

// localDUTInfoFilePath returns the path of the local dut info file for the given DUT name.
func localDUTInfoFilePath(dutName string) (string, error) {
	return filepath.Join(localDUTInfoDirPath(), fmt.Sprintf("%s.json", dutName)), nil
}

// localDUTInfoDirPath returns the path to the cache directory for the given DUT for PARIS.
func localDUTInfoDirPath() string {
	return filepath.Join(os.Getenv("AUTOTEST_DIR"), "swarming_state")
}

// retrieveLocalState read DUT state data from local file and unmarshal the data.
// If the read fails due to target file not exists, the method will initialize
// an empty localDUTState.
func (s *store) retrieveLocalState() error {
	filePathForDut, err := localDUTInfoFilePath(s.dutHostname)
	if err != nil {
		return errors.Annotate(err, "retrive local state").Err()
	}
	data, err := ioutil.ReadFile(filePathForDut)
	if os.IsNotExist(err) {
		// If the file not exists we Marshal and Unmarshal a nil value here
		// to take advantage of Unmarshal initializing nested maps.
		data, err = s.LocalDUTState.marshal()
		if err != nil {
			return errors.Annotate(err, "retrive local state").Err()
		}
	} else if err != nil {
		return errors.Annotate(err, "retrive local state").Err()
	}
	if err := s.LocalDUTState.unmarshal(data); err != nil {
		return errors.Annotate(err, "retrive local state").Err()
	}
	return nil
}
