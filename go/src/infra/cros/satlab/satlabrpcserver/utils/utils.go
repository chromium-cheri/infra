// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package utils

import (
	"context"
	"log"
	"math"
	"os"
	"sort"

	"golang.org/x/crypto/ssh"

	cmd_common "infra/cros/cmd/common_lib/common"
	"infra/cros/satlab/common/site"
	pb "infra/cros/satlab/satlabrpcserver/proto"
	"infra/cros/satlab/satlabrpcserver/utils/constants"
)

// ReadSSHKey read a ssh private key file and then parse it to `ssh.Signer`
func ReadSSHKey(path string) (ssh.Signer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Can't read the ssh private key from %v", path)
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(b)
	if err != nil {
		log.Printf("Parse private key error, got %v", err)
		return nil, err
	}
	return signer, nil
}

// NearlyEqual check two float points are nearly equal.
func NearlyEqual(a, b float64) bool {
	return math.Abs(a-b) <= constants.F64Epsilon*(math.Abs(a)+math.Abs(b))
}

func AddLoggingContext(ctx context.Context) context.Context {
	// source log file from env-var
	logfilename := site.GetRPCServerLogFile()
	// append logs to the existing logfile
	logFile, err := os.OpenFile(logfilename, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
	if err != nil {
		log.Fatalf("Unable to open log file %v", err)
	}
	// format:
	// 1. time
	// 2. logging_level (DEBUG, INFO, WARNING, ERROR, CRITICAL)
	// 3. process_id
	// 4. filename
	// Last: message to output
	format := `[%{time:2006-01-02T15:04:05.00Z07:00} | %{level:-8s} | pid:%{pid} | %{shortfile}] ` +
		`%{message}`
	logCfg := cmd_common.LoggerConfig{Out: logFile, Format: format}
	return logCfg.Use(ctx)
}

// getPriority get the DUT priority
func getPriority(d *pb.Dut) int {
	if d.Hostname == "" && d.IsConnected && d.ServoSerial != constants.ServoNotDetected {
		return 0
	} else if d.Hostname != "" && d.IsConnected {
		return 1
	} else if d.Hostname != "" && !d.IsConnected {
		return 2
	} else if d.ServoSerial == constants.ServoNotDetected {
		return 3
	} else {
		return 4
	}
}

// SortDUTs sort the list of DUTs. If the priority is the same.
// We compare the IP address.
//
// The order is following
// 1. unenrolled DUTs that connected.
// 2. enrolled DUTs that connected.
// 3. enrolled DUTs that are not connected.
// 4. DUTs with servo connectivity issues.
// 5. DUTs with connection issues. (not pingable and no test image)
func SortDUTs(in []*pb.Dut) []*pb.Dut {
	out := make([]*pb.Dut, len(in))
	copy(out, in)

	sort.SliceStable(out, func(i, j int) bool {
		pi := getPriority(out[i])
		pj := getPriority(out[j])
		if pi == pj {
			return out[i].Address < out[j].Address
		} else {
			return pi < pj
		}
	})

	return out
}
