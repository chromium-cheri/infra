// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// CBI corruption detection and repair logic. go/cbi-auto-recovery-dd
package cros

import (
	"context"
	"regexp"
	"time"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"

	"go.chromium.org/luci/common/errors"
)

// CBILocation stores the port and address needed to reference CBI contents in
// EEPROM.
type CBILocation struct {
	port    string
	address string
}

const (
	locateCBICommand = "ectool locatechip 0 0"
	locateCBIRegex   = `Port:\s(\d+).*Address:\s(0x\d+)`
)

// repairCbi repairs CBI contents on the DUT by writing the CBI contents stored
// in UFS to CBI EEPROM on the DUT.
// TODO(b/235000813) Implement
func repairCBI(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Repairing CBI")
	return nil
}

// cbiIsCorrupt checks if the CBI contents on the DUT match what was previously
// stored in UFS. If not, then the CBI contents have been corrupted.
// TODO(b/235000813) Implement
func cbiIsCorrupt(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Checking if CBI is corrupt")
	return nil
}

// cbiIsPresent checks if CBI is present on the DUT.
// TODO(b/235000813) Implement
func cbiIsPresent(ctx context.Context, info *execs.ExecInfo) error {
	_, err := getCBILocation(ctx, info)
	if err != nil {
		return err
	}
	return nil
}

// getCBILocation uses the `ectool locatechip` utility to get the CBILocation
// from the DUT. Will return an error if the DUT doesn't support CBI or if it
// wasn't able to reach the DUT.
func getCBILocation(ctx context.Context, info *execs.ExecInfo) (*CBILocation, error) {
	run := info.NewRunner(info.RunArgs.DUT.Name)
	locateCBIOutput, err := run(ctx, time.Second, locateCBICommand)
	if err != nil {
		return nil, errors.Annotate(err,
			"Unable to determine if CBI is present on the DUT").Err()
	}

	cbiLocation := buildCBILocation(locateCBIOutput)
	if cbiLocation == nil {
		return nil, errors.Reason(
			"No CBI contents were found on the DUT").Err()
	}
	log.Infof(ctx, "Found CBI contents on the DUT")
	return cbiLocation, err
}

// buildCBILocation creates a CBILocation struct from the text output of an
// `ectool locatechip` call. Will return an error if the output doesn't contain
// the address and a port of the CBI contents.
func buildCBILocation(locateCBIOutput string) *CBILocation {
	r, _ := regexp.Compile(locateCBIRegex)
	match := r.FindStringSubmatch(locateCBIOutput)
	if len(match) != 3 {
		return nil
	}
	return &CBILocation{
		port:    match[1],
		address: match[2],
	}
}

func init() {
	execs.Register("cros_repair_cbi", repairCBI)
	execs.Register("cros_cbi_is_corrupt", cbiIsCorrupt)
	execs.Register("cros_cbi_is_present", cbiIsPresent)
}
