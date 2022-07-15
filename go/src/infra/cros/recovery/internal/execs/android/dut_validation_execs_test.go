// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/cros/recovery/internal/execs"

	"infra/cros/recovery/tlw"
)

func TestHasAndroidDutBoardExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("hasAndroidDutBoardExec", t, func() {
		Convey("Attached DUT board is present - no error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							Model:              "model",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutBoardExec(ctx, info), ShouldBeNil)
		})
		Convey("Missing attached DUT board - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Model:              "model",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutBoardExec(ctx, info), ShouldNotBeNil)
		})
		Convey("ChromeOs DUT  with board - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Chromeos: &tlw.ChromeOS{
							Board:        "board",
							Model:        "model",
							SerialNumber: "serialNumber",
						},
					},
				},
			}
			So(hasAndroidDutBoardExec(ctx, info), ShouldNotBeNil)
		})
	})
}

func TestHasAndroidDutModelExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("hasAndroidDutModelExec", t, func() {
		Convey("Attached DUT model is present - no error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							Model:              "model",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutModelExec(ctx, info), ShouldBeNil)
		})
		Convey("Missing attached DUT model - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutModelExec(ctx, info), ShouldNotBeNil)
		})
		Convey("ChromeOs DUT with model - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Chromeos: &tlw.ChromeOS{
							Board:        "board",
							Model:        "model",
							SerialNumber: "serialNumber",
						},
					},
				},
			}
			So(hasAndroidDutModelExec(ctx, info), ShouldNotBeNil)
		})
	})
}

func TestHasAndroidDutSerialNumberExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("hasAndroidDutSerialNumberExec", t, func() {
		Convey("Attached DUT serial number is present - no error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							Model:              "model",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutSerialNumberExec(ctx, info), ShouldBeNil)
		})
		Convey("Missing attached DUT serial number - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							Model:              "model",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutSerialNumberExec(ctx, info), ShouldNotBeNil)
		})
		Convey("ChromeOs DUT with serial number - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Chromeos: &tlw.ChromeOS{
							Board:        "board",
							Model:        "model",
							SerialNumber: "serialNumber",
						},
					},
				},
			}
			So(hasAndroidDutSerialNumberExec(ctx, info), ShouldNotBeNil)
		})
	})
}

func TestHasAndroidDutAssociatedHostExec(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("hasAndroidDutAssociatedHostExec", t, func() {
		Convey("Attached DUT associated hostname is present - no error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:              "board",
							Model:              "model",
							SerialNumber:       "serialNumber",
							AssociatedHostname: "associatedHostname",
						},
					},
				},
			}
			So(hasAndroidDutAssociatedHostExec(ctx, info), ShouldBeNil)
		})
		Convey("Missing attached DUT associated hostname - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Android: &tlw.Android{
							Board:        "board",
							Model:        "model",
							SerialNumber: "serialNumber",
						},
					},
				},
			}
			So(hasAndroidDutAssociatedHostExec(ctx, info), ShouldNotBeNil)
		})
		Convey("ChromeOs DUT - returns error", func() {
			info := &execs.ExecInfo{
				RunArgs: &execs.RunArgs{
					DUT: &tlw.Dut{
						Chromeos: &tlw.ChromeOS{
							Board:        "board",
							Model:        "model",
							SerialNumber: "serialNumber",
						},
					},
				},
			}
			So(hasAndroidDutAssociatedHostExec(ctx, info), ShouldNotBeNil)
		})
	})
}
