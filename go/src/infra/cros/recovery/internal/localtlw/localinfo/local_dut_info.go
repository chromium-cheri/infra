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

	"infra/cros/recovery/tlw"
)

// Store holds a DUT's LocalDUTState and dut host name.
type Store struct {
	LocalDUTState
	dutHostname string
}

// Close writes the LocalDUTState back to disk.
func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	data, err := Marshal(&s.LocalDUTState)
	if err != nil {
		return errors.Annotate(err, "close").Err()
	}
	filePathForDut, err := localDUTInfoFilePath(s.dutHostname)
	if err != nil {
		return errors.Annotate(err, "close").Err()
	}
	// Write DUT state into a local file named by DUT's hostname.
	if err := ioutil.WriteFile(filePathForDut, data, 0666); err != nil {
		return errors.Annotate(err, "close").Err()
	}
	return nil
}

// Open loads the LocalDUTInfo for the DUT.
func Open(dut *tlw.Dut) (*Store, error) {
	s := Store{dutHostname: dut.Name}
	if err := s.retrieveLocalState(); err != nil {
		return nil, errors.Annotate(err, "open").Err()
	}
	s.LocalDUTState.HostState = dut.State
	return &s, nil
}

// localDUTInfoFilePath returns the path of the local dut info file for the given DUT name.
func localDUTInfoFilePath(dutName string) (string, error) {
	currentPath, err := os.Getwd()
	if err != nil {
		return "", errors.Annotate(err, "local dut info file path").Err()
	}
	return filepath.Join(currentPath, fmt.Sprintf("%s-local-info.json", dutName)), nil
}

// retrieveLocalState read DUT state data from local file and unmarshal the data.
// If the read fails due to target file not exists, the method will initialize
// an empty LocalDUTState.
func (s *Store) retrieveLocalState() error {
	filePathForDut, err := localDUTInfoFilePath(s.dutHostname)
	if err != nil {
		return errors.Annotate(err, "retrive local state").Err()
	}
	data, err := ioutil.ReadFile(filePathForDut)
	if err != nil && !os.IsNotExist(err) {
		return errors.Annotate(err, "retrive local state").Err()
	}
	if os.IsNotExist(err) {
		// If the file not exists we Marshal and Unmarshal a nil value here
		// to take advantage of Unmarshal initializing nested maps.
		data, err = Marshal(nil)
		if err != nil {
			return errors.Annotate(err, "retrive local state").Err()
		}
	}
	if err := Unmarshal(data, &s.LocalDUTState); err != nil {
		return errors.Annotate(err, "retrive local state").Err()
	}
	return nil
}
