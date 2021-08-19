// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"log"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

// Result holds result data from provisionign the DUT.
type Result struct {
	Out *api.DutOutput
	Err error
}

func (r *Result) withError(err error) *Result {
	r.Err = err
	return r
}

// Run runs provisioning software dependencies per DUT.
func Run(in *api.DutInput, localAddr string) (res *Result) {
	res = &Result{
		Out: &api.DutOutput{
			Id: in.GetId(),
		},
	}
	if in == nil {
		res.Err = errors.Reason("run provision: DUT input is empty").Err()
		return
	}
	if localAddr == "" {
		res.Err = errors.Reason("run provision: local address is not provided").Err()
		return
	}
	// TODO(otabek@) Ad logic t detect soft-dependency and run it.
	log.Printf("Starting provisioning of %q", in.GetId().GetValue())
	return
}
