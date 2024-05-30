// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"strings"
	"testing"

	"infra/device_manager/internal/model"
)

func Test_isDeviceNeedsUpdate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name       string
		oldDevice  model.Device
		newDevice  model.Device
		wantBool   bool
		wantErrStr string
	}{
		{
			name: "fail; different Device IDs",
			oldDevice: model.Device{
				ID: "d1",
			},
			newDevice: model.Device{
				ID: "d2",
			},
			wantBool:   false,
			wantErrStr: "isDeviceNeedsUpdate: comparing two different devices",
		},
		{
			name: "pass; different DeviceAddress",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "2.2.2.2:2",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			wantBool:   true,
			wantErrStr: "",
		},
		{
			name: "pass; different DeviceType",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_VIRTUAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			wantBool:   true,
			wantErrStr: "",
		},
		{
			name: "pass; different SchedulableLabels",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-different-1"},
					},
				},
				IsActive: true,
			},
			wantBool:   true,
			wantErrStr: "",
		},
		{
			name: "pass; different IsActive",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: false,
			},
			wantBool:   true,
			wantErrStr: "",
		},
		{
			name: "pass; Device fields are the same",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			wantBool:   false,
			wantErrStr: "",
		},
		{
			name: "pass; Device fields are the same and SchedulableLabels are in different order",
			oldDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
					"label-test-2": model.LabelValues{
						Values: []string{"test-value-2"},
					},
				},
				IsActive: true,
			},
			newDevice: model.Device{
				ID:            "d1",
				DeviceAddress: "1.1.1.1:1",
				DeviceType:    "DEVICE_TYPE_PHYSICAL",
				SchedulableLabels: model.SchedulableLabels{
					"label-test-2": model.LabelValues{
						Values: []string{"test-value-2"},
					},
					"label-test": model.LabelValues{
						Values: []string{"test-value-1"},
					},
				},
				IsActive: true,
			},
			wantBool:   false,
			wantErrStr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotBool, gotErr := isDeviceNeedsUpdate(ctx, tt.oldDevice, tt.newDevice)

			if gotBool != tt.wantBool {
				t.Errorf("isDeviceNeedsUpdate() gotBool = %v, wantBool %v", gotBool, tt.wantBool)
			}
			if gotErr != nil && !strings.Contains(gotErr.Error(), tt.wantErrStr) {
				t.Errorf("isDeviceNeedsUpdate() gotErr = %s, wantErr %s", gotErr.Error(), tt.wantErrStr)
			}
		})
	}
}
