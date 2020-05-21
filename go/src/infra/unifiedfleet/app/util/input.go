// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"fmt"
	"strings"
)

const (
	machineCollection             string = "machines"
	rackCollection                string = "racks"
	vmCollection                  string = "vms"
	chromePlatformCollection      string = "chromeplatforms"
	machineLSECollection          string = "machineLSEs"
	rackLSECollection             string = "rackLSEs"
	nicCollection                 string = "nics"
	kvmCollection                 string = "kvms"
	rpmCollection                 string = "rpms"
	dracCollection                string = "dracs"
	switchCollection              string = "switches"
	vlanCollection                string = "vlans"
	machineLSEPrototypeCollection string = "machineLSEPrototypes"
	rackLSEPrototypeCollection    string = "rackLSEPrototypes"
	defaultPageSize               int32  = 100
	maxPageSize                   int32  = 1000

	// DefaultImporter refers to the user of the cron job importer
	DefaultImporter string = "crimson-importer"
)

const separator string = "/"

// GetPageSize gets the correct page size for List pagination
func GetPageSize(pageSize int32) int32 {
	switch {
	case pageSize == 0:
		return defaultPageSize
	case pageSize > maxPageSize:
		return maxPageSize
	default:
		return pageSize
	}
}

// RemovePrefix extracts string appearing after a "/"
func RemovePrefix(name string) string {
	// Get substring after a string.
	name = strings.TrimSpace(name)
	pos := strings.Index(name, separator)
	if pos == -1 {
		return name
	}
	adjustedPos := pos + len(separator)
	if adjustedPos >= len(name) {
		return name
	}
	return name[adjustedPos:]
}

// AddPrefix adds the prefix for a given resource name
func AddPrefix(kind, entity string) string {
	return fmt.Sprintf("%s%s%s", getCollection(kind), separator, entity)
}

func getCollection(kind string) string {
	switch strings.ToLower(kind) {
	case "rack":
		return rackCollection
	case "machine":
		return machineCollection
	case "vm":
		return vmCollection
	case "chromeplatform":
		return chromePlatformCollection
	case "machinelse":
		return machineLSECollection
	case "racklse":
		return rackLSECollection
	case "nic":
		return nicCollection
	case "kvm":
		return kvmCollection
	case "rpm":
		return rpmCollection
	case "drac":
		return dracCollection
	case "switch":
		return switchCollection
	case "vlan":
		return vlanCollection
	case "machinelseprototype":
		return machineLSEPrototypeCollection
	case "racklseprototype":
		return rackLSEPrototypeCollection
	}
	return ""
}
