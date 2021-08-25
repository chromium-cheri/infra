// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.


package inventory

// NewModemInfo return a new zero value indtsnce of ModemInfo.
func NewModemInfo() *ModemInfo {
	return &ModemInfo{
		Modem: new(Modem),
		Sim: new(SIMInfo),
	}
}


