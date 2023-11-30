// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package utils

import (
	"math/rand"
	"testing"

	pb "infra/cros/satlab/satlabrpcserver/proto"
	"infra/cros/satlab/satlabrpcserver/utils/constants"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func Test_SortingDUTs(t *testing.T) {
	t.Parallel()

	// create an expected result
	expected := createDUTsHelper()

	// shuffle the list
	in := shuffleDUTs(expected)

	predict := SortDUTs(in)

	// Assert
	// ignore generated pb code
	ignorePBFieldOpts := cmpopts.IgnoreUnexported(pb.Dut{})
	if diff := cmp.Diff(expected, predict, ignorePBFieldOpts); diff != "" {
		t.Errorf("unexpected ordering: %s", diff)
	}
}

// createDUTsHelper create a list of DUTs
// The order is following
// 1. unenrolled DUTs that connected.
// 2. enrolled DUTs that connected.
// 3. enrolled DUTs that are not connected.
// 4. DUTs with servo connectivity issues.
// 5. DUTs with connection issues. (not pingable and no test image)
func createDUTsHelper() []*pb.Dut {
	unEnrolledDUT := &pb.Dut{
		Hostname:    "",
		IsConnected: true,
	}
	unEnrolledDUTWithServo := &pb.Dut{
		Hostname:    "",
		IsConnected: true,
		ServoSerial: "servo_serial",
	}
	enrolledDUT := &pb.Dut{
		Hostname:    "hostname1",
		IsConnected: true,
	}
	enrolledDUTWithServo := &pb.Dut{
		Hostname:    "hostname2",
		IsConnected: true,
		ServoSerial: "servo_serial",
	}
	enrolledAndDisconnectedDUT := &pb.Dut{
		Hostname:    "hostname3",
		IsConnected: false,
	}
	enrolledAndDisconnectedDUTWithServo := &pb.Dut{
		Hostname:    "hostname4",
		IsConnected: false,
		ServoSerial: "servo_serial",
	}
	unEnrolledDUTWithNotDetectedServo := &pb.Dut{
		Hostname:    "",
		IsConnected: true,
		ServoSerial: constants.ServoNotDetected,
	}
	unConnectedDUTs := &pb.Dut{
		Hostname:    "",
		IsConnected: false,
	}

	return []*pb.Dut{
		unEnrolledDUT,
		unEnrolledDUTWithServo,
		enrolledDUT,
		enrolledDUTWithServo,
		enrolledAndDisconnectedDUT,
		enrolledAndDisconnectedDUTWithServo,
		unEnrolledDUTWithNotDetectedServo,
		unConnectedDUTs,
	}
}

// shuffleDUTs shuffle the list of DUTs
func shuffleDUTs(in []*pb.Dut) []*pb.Dut {
	out := in[:]
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
