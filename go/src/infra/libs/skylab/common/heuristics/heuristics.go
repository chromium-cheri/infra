// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package heuristics

import (
	"io/fs"
	"math"
	"os"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/errors"
)

// LooksLikeSatlabRemoteAccessContainer determines whether the container we are running on looks like
// a satlab remote access container.
func LooksLikeSatlabRemoteAccessContainer() (bool, error) {
	_, err := os.Stat("/usr/local/bin/get_host_identifier")
	if err == nil {
		// Happy path, we're in a satlab remote access container.
		return true, nil
	}
	if ok := errors.Is(err, fs.ErrNotExist); !ok {
		// Semi-happy path, we successfully determined that we're not in a satlab remote access container.
		return false, nil
	}
	return false, errors.Annotate(err, "looks like satlab remote access container").Err()
}

// LooksLikeSatlabDevice returns whether a hostname or botID appears to be a satlab-managed device.
// This function exists so that we use the same heuristic everywhere when identifying satlab devices.
func LooksLikeSatlabDevice(hostname string) bool {
	h := strings.TrimPrefix(hostname, "crossk-")
	return strings.HasPrefix(h, "satlab")
}

// LooksLikeLabstation returns whether a hostname or botID appears to be a labstation or not.
// This function exists so that we always use the same heuristic everywhere when identifying labstations.
func LooksLikeLabstation(hostname string) bool {
	return strings.Contains(hostname, "labstation")
}

// LooksLikeHeader heuristically determines whether a CSV line looks like
// a CSV header for the MCSV format.
func LooksLikeHeader(rec []string) bool {
	if len(rec) == 0 {
		return false
	}
	return strings.EqualFold(rec[0], "name")
}

// LooksLikeCrosskBotName checks whether the name in question begins with "crossk-".
// This prefix reliably identifies a CrOSSkylabAdmin swarming bot (and distinguishes it from a DUT hostname).
func LooksLikeCrosskBotName(name string) bool {
	return strings.HasPrefix(name, "crossk-")
}

// NormalizeBotNameToDeviceName takes a bot name or a DUT name and normalizes it to a DUT name.
// If the input is not a bot name or DUT name, then the results are undefined.
func NormalizeBotNameToDeviceName(name string) string {
	return strings.TrimPrefix(name, "crossk-")
}

// looksLikeValidPool heuristically checks a string to see if it looks like a valid pool.
// A heuristically valid pool name contains only a-z, A-Z, 0-9, -, and _ .
// A pool name cannot begin with - and 0-9 .
var LooksLikeValidPool = regexp.MustCompile(`\A[A-Za-z_][-A-Za-z0-9_]*\z`).MatchString

// NormalizeTextualData lowercases data and removes leading and trailing whitespace.
func NormalizeTextualData(data string) string {
	return strings.ToLower(strings.TrimSpace(data))
}

// IsMilestoneSignedInteger detects whether an integer is a "milestone" integer, in this a milestone
// is defined to be one of the following:
//
//	a) a power of 2
//	b) a power of 10
//	c) one less than an (a) or a (b)
//	d) one more than an (a) or a (b)
//
// The reason for this is to enable us to emit log messages inside a loop and very quickly estimate the
// size of the dataset.
//
// > i := 0
// > datastore.Run(ctx, ..., func () {
// >   if IsMilestoneSignedInteger(int64(i)) {
// >     log.Infof(ctx, "saw index %d!", i)
// >   }
// >   i++
// > })
//
// There are two reasonable types of indices to use, one of which is "0" when processing the first record
// the other is "1" when processing the first record. We want to enable the user to just pass the raw index
// into the IsMilestoneSignedInteger(...) function without needing to worry about off by one errors.
//
// Also, perfect powers of two or powers of ten are likely to appear in the wild, so we want to make it easy to
// see when we've hit one exactly.
func IsMilestoneSignedInteger(x int64) bool {
	if 0 <= x && x <= 5 {
		return true
	}
	return x == math.MaxInt64 || isMilestonePower(x-1) || isMilestonePower(x) || isMilestonePower(x+1)
}

// isMilestonePower checks whether an int64 is a power of 2 or a power of 10.
func isMilestonePower(x int64) bool {
	return (x == 1 ||
		x == 2 ||
		x == 4 ||
		x == 8 ||
		x == 16 ||
		x == 32 ||
		x == 64 ||
		x == 128 ||
		x == 256 ||
		x == 512 ||
		x == 1024 ||
		x == 2048 ||
		x == 4096 ||
		x == 8192 ||
		x == 16384 ||
		x == 32768 ||
		x == 65536 ||
		x == 131072 ||
		x == 262144 ||
		x == 524288 ||
		x == 1048576 ||
		x == 2097152 ||
		x == 4194304 ||
		x == 8388608 ||
		x == 16777216 ||
		x == 33554432 ||
		x == 67108864 ||
		x == 134217728 ||
		x == 268435456 ||
		x == 536870912 ||
		x == 1073741824 ||
		x == 2147483648 ||
		x == 4294967296 ||
		x == 8589934592 ||
		x == 17179869184 ||
		x == 34359738368 ||
		x == 68719476736 ||
		x == 137438953472 ||
		x == 274877906944 ||
		x == 549755813888 ||
		x == 1099511627776 ||
		x == 2199023255552 ||
		x == 4398046511104 ||
		x == 8796093022208 ||
		x == 17592186044416 ||
		x == 35184372088832 ||
		x == 70368744177664 ||
		x == 140737488355328 ||
		x == 281474976710656 ||
		x == 562949953421312 ||
		x == 1125899906842624 ||
		x == 2251799813685248 ||
		x == 4503599627370496 ||
		x == 9007199254740992 ||
		x == 18014398509481984 ||
		x == 36028797018963968 ||
		x == 72057594037927936 ||
		x == 144115188075855872 ||
		x == 288230376151711744 ||
		x == 576460752303423488 ||
		x == 1152921504606846976 ||
		x == 2305843009213693952 ||
		x == 10 ||
		x == 100 ||
		x == 1000 ||
		x == 10000 ||
		x == 100000 ||
		x == 1000000 ||
		x == 10000000 ||
		x == 100000000 ||
		x == 1000000000 ||
		x == 10000000000 ||
		x == 100000000000 ||
		x == 1000000000000 ||
		x == 10000000000000 ||
		x == 100000000000000 ||
		x == 1000000000000000 ||
		x == 10000000000000000 ||
		x == 100000000000000000 ||
		x == 1000000000000000000)
}

// LooksLikeFieldMask checks whether a given string looks like a field mask.
var LooksLikeFieldMask = regexp.MustCompile(`\A[a-z][A-Za-z0-9\.]*\z`).MatchString

// TaskType is the high level type of a task such as repair or audit. It indicates what
// implementation (legacy or paris) and what level of stability (prod vs canary) should be used.
type TaskType int

const (
	// LegacyTaskType is the type for the legacy (autotest) based repair flow.
	LegacyTaskType TaskType = 0
	// ProdTaskType refers to the paris task on the prod cipd label.
	ProdTaskType TaskType = 100
	// LatestTaskType refers to the paris task on the latest cipd label.
	LatestTaskType TaskType = 200
)
