// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"strings"
	"testing"
	"time"

	"infra/device_manager/internal/database"
	"infra/device_manager/internal/frontend"
	"infra/device_manager/internal/model"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
)

func Test_isDeviceNeedsUpdate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	tests := []struct {
		name      string
		oldDevice model.Device
		newDevice model.Device
		wantBool  bool
		panicMsg  string
	}{
		{
			name: "fail; different Device IDs",
			oldDevice: model.Device{
				ID: "d1",
			},
			newDevice: model.Device{
				ID: "d2",
			},
			wantBool: false,
			panicMsg: "comparing two different devices d1 and d2",
		},
		{
			name: "pass; no update on different DeviceAddress",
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
			wantBool: false,
			panicMsg: "",
		},
		{
			name: "pass; no update on different DeviceType",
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
			wantBool: false,
			panicMsg: "",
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
			wantBool: true,
			panicMsg: "",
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
			wantBool: true,
			panicMsg: "",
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
			wantBool: false,
			panicMsg: "",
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
			wantBool: false,
			panicMsg: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if tt.panicMsg != "" && r == nil {
					t.Errorf("The code did not panic")
				} else if tt.panicMsg != "" && r != nil {
					if err, ok := r.(error); ok && !strings.Contains(err.Error(), tt.panicMsg) {
						t.Errorf("Wrong panic message: got %q, want %q", err.Error(), tt.panicMsg)
					}
				}
			}()

			t.Parallel()

			gotBool := areLabelsOrActiveStateDifferent(ctx, tt.oldDevice, tt.newDevice)

			if gotBool != tt.wantBool {
				t.Errorf("areLabelsOrActiveStateDifferent() gotBool = %v, wantBool %v", gotBool, tt.wantBool)
			}
		})
	}
}

func TestImportUFSDevices(t *testing.T) {
	t.Parallel()

	devicesTableColumns := []string{
		"id",
		"dut_id",
		"device_address",
		"device_type",
		"device_state",
		"schedulable_labels",
		"created_time",
		"last_updated_time",
		"is_active",
	}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()
	// mock.ExpectBegin()
	mock.ExpectQuery(`SELECT (.+) FROM "Devices"`).
		WillReturnRows(
			sqlmock.NewRows(devicesTableColumns).
				AddRow("dut1", "C1234", "", "DEVICE_TYPE_PHYSICAL", "DEVICE_STATE_AVAILABLE", "{}", time.Now(), time.Now(), true))
	mock.ExpectExec("UPDATE")

	clients := frontend.ServiceClients{
		UFSClient: fakeUFSClient{},
		DBClient:  database.Client{Conn: db},
	}
	if err := ImportUFSDevices(context.Background(), clients, ""); err != nil {
		t.Errorf("importUFSDevices() get error, want nil: %s", err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectation error: %s", err)
	}
}

type fakeUFSClient struct {
	ufsAPI.FleetClient
}

func (c fakeUFSClient) ListMachineLSEs(ctx context.Context, in *ufsAPI.ListMachineLSEsRequest, opts ...grpc.CallOption) (*ufsAPI.ListMachineLSEsResponse, error) {
	return nil, nil
}

func (c fakeUFSClient) ListSchedulingUnits(ctx context.Context, in *ufsAPI.ListSchedulingUnitsRequest, opts ...grpc.CallOption) (*ufsAPI.ListSchedulingUnitsResponse, error) {
	return nil, nil
}
