// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"fmt"

	"golang.org/x/exp/rand"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/testutils"
)

const (
	mockDevicesCount    = 18000
	minLabelsPerDevice  = 10
	maxLabelsPerDevice  = 70
	minValuesPerLabel   = 1
	maxValuesPerLabel   = 3
	minLabelValueLength = 5
	maxLabelValueLength = 40
)

// GetMockDevices generates mock devices with varying labels and value lengths.
func GetMockDevices() []*fleetconsolerpc.Device {
	fmt.Printf("Generating %d mock devices, min labels: %d, max labels: %d, min values per label: %d, max values per label: %d, min label value length: %d, max label value length: %d", mockDevicesCount, minLabelsPerDevice, maxLabelsPerDevice, minValuesPerLabel, maxValuesPerLabel, minLabelValueLength, maxLabelValueLength)
	devices := make([]*fleetconsolerpc.Device, 0, mockDevicesCount)
	for i := 0; i < mockDevicesCount; i++ {
		builder := testutils.NewDeviceBuilder()
		builder.WithID(fmt.Sprintf("device-%d", i))

		numLabels := rand.Intn(maxLabelsPerDevice-minLabelsPerDevice+1) + minLabelsPerDevice
		for j := 0; j < numLabels; j++ {
			labelKey := fmt.Sprintf("label-%d", j)

			numValues := rand.Intn(maxValuesPerLabel-minValuesPerLabel+1) + minValuesPerLabel
			labelValues := make([]string, 0, numValues)
			for k := 0; k < numValues; k++ {
				length := rand.Intn(maxLabelValueLength-minLabelValueLength+1) + minLabelValueLength
				labelValues = append(labelValues, generateRandomString(length))

			}
			builder.WithLabel(labelKey, labelValues)
		}
		devices = append(devices, builder.Build())
	}
	return devices
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
