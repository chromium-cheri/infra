// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand"
	"os"
	"testing"
	"time"

	pb "infra/cros/satlab/satlabrpcserver/proto"
	"infra/cros/satlab/satlabrpcserver/utils/constants"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func createFilesHelper(t *testing.T) {
	for i := 0; i < 5; i++ {
		fp, err := os.Create(fmt.Sprintf("./temp/%d.data", i))
		if err != nil {
			t.Fatalf("can not create file")
		}

		if _, err = fp.WriteString(fmt.Sprintf("content: %d", i)); err != nil {
			t.Fatalf("can write content")
		}

		fp.Close()
	}
}

func Test_TarFolder(t *testing.T) {
	t.Parallel()

	err := os.Mkdir("./temp", 0755)
	if err != nil {
		t.Fatalf("can not create temp folder")
	}
	// clean up the directory
	defer func() {
		os.RemoveAll("./temp")
		os.Remove("./temp")
	}()

	createFilesHelper(t)

	out := "out.tar.gz"
	err = TarGz("./temp", out)
	defer os.Remove(out)
	if err != nil {
		t.Errorf("can not tar the files")
	}

	f, err := os.Open(out)
	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Errorf("can not create gzip reader")
	}
	tr := tar.NewReader(gr)

	files := []string{}

	for {
		n, err := tr.Next()
		if err == io.EOF {
			break
		}

		if err != nil {
			t.Errorf("can not read the header")
			break
		}

		files = append(files, n.Name)
	}

	expected := []string{
		"./temp/0.data",
		"./temp/1.data",
		"./temp/2.data",
		"./temp/3.data",
		"./temp/4.data",
	}

	s := func(a, b string) bool {
		return a < b
	}
	if diff := cmp.Diff(files, expected, cmpopts.SortSlices(s)); diff != "" {
		t.Errorf("unexpected error")
	}
}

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
		Address:     "192.168.231.10",
		Hostname:    "",
		IsConnected: true,
	}
	unEnrolledDUTWithServo := &pb.Dut{
		Address:     "192.168.231.11",
		Hostname:    "",
		IsConnected: true,
		ServoSerial: "servo_serial",
	}
	enrolledDUT := &pb.Dut{
		Address:     "192.168.231.12",
		Hostname:    "hostname1",
		IsConnected: true,
	}
	enrolledDUTWithServo := &pb.Dut{
		Address:     "192.168.231.13",
		Hostname:    "hostname2",
		IsConnected: true,
		ServoSerial: "servo_serial",
	}
	enrolledAndDisconnectedDUT := &pb.Dut{
		Address:     "192.168.231.14",
		Hostname:    "hostname3",
		IsConnected: false,
	}
	enrolledAndDisconnectedDUTWithServo := &pb.Dut{
		Address:     "192.168.231.15",
		Hostname:    "hostname4",
		IsConnected: false,
		ServoSerial: "servo_serial",
	}
	unEnrolledDUTWithNotDetectedServo := &pb.Dut{
		Address:     "192.168.231.16",
		Hostname:    "",
		IsConnected: true,
		ServoSerial: constants.ServoNotDetected,
	}
	unConnectedDUTs := &pb.Dut{
		Address:     "192.168.231.17",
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
	out := make([]*pb.Dut, len(in))
	copy(out, in)
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
