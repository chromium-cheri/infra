// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"log"
	"sync"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

// Data holds info for provisioning.
// Create separate structure to visual provided data.
type Data struct {
	In        *api.DUTInput
	Out       *api.DUTOutput
	LocalAddr string
}

// Run runs provisioning software dependencies per DUT.
func Run(d *Data, wg *sync.WaitGroup) error {
	defer wg.Done()
	if d == nil || d.In == nil {
		return errors.Reason("run provision: input data is empty").Err()
	}
	// TODO(otabek@) Ad logic t detect soft-dependency and run it.
	log.Printf("Starting provisioning of %q", d.In.GetId().GetValue())
	return nil
}
