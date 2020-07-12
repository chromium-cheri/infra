// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"fmt"
	"strconv"
)

// message for filtering
const (
	FilterConditionSeparator string = ":"
	Lab                      string = "lab"
	ATL                      string = "atl"
	ACS                      string = "acs"
	Browser                  string = "browser"
	ATLLab                   string = "atl-lab:"
	ACSLab                   string = "acs-lab:"
	BrowserLab               string = "browser-lab:"
	CrOSLab                  string = "cros-lab:"
)

// GetBrowserLabName return a resource name with browser lab prefix and a given user-specified raw name.
func GetBrowserLabName(raw string) string {
	return fmt.Sprintf("%s%s", BrowserLab, raw)
}

// GetATLLabName returns a resource name with atl-lab prefix and a given user-specified raw name.
func GetATLLabName(raw string) string {
	return fmt.Sprintf("%s%s", ATLLab, raw)
}

// GetCrOSLabName returns a resource name with ChromeOS lab prefix and a given user-specified raw name.
func GetCrOSLabName(raw string) string {
	return fmt.Sprintf("%s%s", CrOSLab, raw)
}

// GetLabPrefix returns the lab prefix for the given lab filter
func GetLabPrefix(filter string) string {
	switch filter {
	case Lab + FilterConditionSeparator + Browser:
		return BrowserLab
	case Lab + FilterConditionSeparator + ATL:
		return ATLLab
	case Lab + FilterConditionSeparator + ACS:
		return ACSLab
	default:
		return ""
	}
}

// Min returns the smaller integer of the two inputs.
func Min(a, b int) int {
	if a <= b {
		return a
	}
	return b
}

// Int64ToStr converts the int64 to string
func Int64ToStr(v int64) string {
	return strconv.Itoa(int(v))
}
