// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package mocks

import (
	"infra/cros/satlab/common/enumeration"

	"github.com/stretchr/testify/mock"
)

type MockEnumeration struct {
	mock.Mock
}

// GetAllServoUSBDevices returns all the USBDevices instance of plugged devices
func (m *MockEnumeration) GetAllServoUSBDevices() ([]*enumeration.USBDevice, error) {
	args := m.Called()
	return args.Get(0).([]*enumeration.USBDevice), args.Error(1)
}
