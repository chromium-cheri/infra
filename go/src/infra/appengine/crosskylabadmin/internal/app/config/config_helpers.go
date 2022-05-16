// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// ComputeProdPermille computes the most applicable prod permille
// for a device.
func (x *RolloutConfig) ComputeProdPermille(hostname string) (int32, error) {
	return x.GetProdPermille(), nil
}

// ComputeLatestPermille computes the most applicable prod permille
// for a device.
func (x *RolloutConfig) ComputeLatestPermille(hostname string) (int32, error) {
	return x.GetLatestPermille(), nil
}
