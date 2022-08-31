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
	Port    string
	Address string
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

// cbiIsPresent checks if CBI is present on the DUT using
// the ectool locatechip utility.
// TODO(b/235000813) Implement
func cbiIsPresent(ctx context.Context, info *execs.ExecInfo) error {
	_, err := getCBILocation(ctx, info)
	if err != nil {
		return err
	}
	return nil
}

func getCBILocation(ctx context.Context, info *execs.ExecInfo) (*CBILocation, error) {
	run := info.NewRunner(info.RunArgs.DUT.Name)
	locateCBIOutput, err := run(ctx, time.Second, locateCBICommand)
	log.Infof(ctx, locateCBIOutput)
	if err != nil {
		return nil, errors.Annotate(err,
			"Unable to determine if CBI is present on the DUT").Err()
	}

	cbiLocation, err := buildCBILocation(locateCBIOutput)
	if err != nil {
		return nil, err
	}
	return cbiLocation, err
}

func buildCBILocation(locateCBIOutput string) (*CBILocation, error) {
	r, _ := regexp.Compile(locateCBIRegex)
	match := r.FindStringSubmatch(locateCBIOutput)
	if len(match) != 3 {
		return nil, errors.Reason(
			"No CBI contents are present on the DUT").Err()
	}

	return &CBILocation{
		Address: match[1],
		Port:    match[2],
	}, nil
}

func init() {
	execs.Register("cros_repair_cbi", repairCBI)
	execs.Register("cros_cbi_is_corrupt", cbiIsCorrupt)
	execs.Register("cros_cbi_is_present", cbiIsPresent)
}
