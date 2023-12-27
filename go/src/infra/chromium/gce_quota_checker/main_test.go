// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	//"context"
	"fmt"
	"os"
	"path"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	//compute "cloud.google.com/go/compute/apiv1"
	//"cloud.google.com/go/compute/apiv1/computepb"

	gceproviderpb "go.chromium.org/luci/gce/api/config/v1"

	"google.golang.org/protobuf/encoding/prototext"
)

func generateVMConfig(project string, zone string, amountMax int32, network string) *gceproviderpb.Configs {
	attributes := &gceproviderpb.VM{
		Project: project,
		NetworkInterface: []*gceproviderpb.NetworkInterface{
			{Network: network},
		},
		Zone: zone,
	}
	amount := &gceproviderpb.Amount{
		Max: amountMax,
	}
	config := &gceproviderpb.Config{
		Attributes: attributes,
		Amount:     amount,
	}
	configs := &gceproviderpb.Configs{
		Vms: []*gceproviderpb.Config{config},
	}
	return configs
}

func writeConfigs(tmpDir string, configs ...*gceproviderpb.Configs) []string {
	var configPaths []string
	for i, config := range configs {
		blob, err := prototext.Marshal(config)
		So(err, ShouldBeNil)
		configPath := path.Join(tmpDir, fmt.Sprintf("config%d.cfg", i))
		os.WriteFile(configPath, blob, 0666)
		configPaths = append(configPaths, configPath)
	}
	return configPaths

}

func initMaps(possibleRegions []string, possibleNetworks []string) (map[string]*regionQuotas, map[string]*quotaVals) {
	quotasPerRegion := make(map[string]*regionQuotas)
	quotasPerNetwork := make(map[string]*quotaVals)
	for _, region := range possibleRegions {
		quotasPerRegion[region] = &regionQuotas{localSSDPerFamilyQuota: make(map[string]*quotaVals)}
	}
	for _, network := range possibleNetworks {
		quotasPerNetwork[network] = &quotaVals{}
	}
	return quotasPerRegion, quotasPerNetwork
}

func TestParseCfgFiles(t *testing.T) {
	t.Parallel()

	possibleRegions := []string{"us-east1", "us-west1", "us-central1"}
	possibleNetworks := []string{"networkA", "networkB"}

	Convey("test multiple projects", t, func() {
		quotasPerRegion, quotasPerNetwork := initMaps(possibleRegions, possibleNetworks)
		configs := []*gceproviderpb.Configs{
			generateVMConfig("projectA", "us-west1-a", 1, possibleNetworks[0]),
			generateVMConfig("projectB", "us-west1-a", 1, possibleNetworks[0]),
		}
		configPaths := writeConfigs(t.TempDir(), configs...)

		parseCfgFiles("projectA", configPaths, possibleRegions, quotasPerRegion, quotasPerNetwork)

		So(quotasPerRegion["us-west1"].instancesQuota.used, ShouldEqual, 1)
	})

	Convey("test multiple zones and regions", t, func() {
		quotasPerRegion, quotasPerNetwork := initMaps(possibleRegions, possibleNetworks)
		configs := []*gceproviderpb.Configs{
			generateVMConfig("project", "us-west1-a", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-west1-b", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-east1-a", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-east1-b", 1, possibleNetworks[0]),
		}
		configPaths := writeConfigs(t.TempDir(), configs...)

		parseCfgFiles("project", configPaths, possibleRegions, quotasPerRegion, quotasPerNetwork)

		So(quotasPerRegion["us-west1"].instancesQuota.used, ShouldEqual, 2)
		So(quotasPerRegion["us-east1"].instancesQuota.used, ShouldEqual, 2)
	})

	Convey("test networks", t, func() {
		quotasPerRegion, quotasPerNetwork := initMaps(possibleRegions, possibleNetworks)
		configs := []*gceproviderpb.Configs{
			generateVMConfig("project", "us-west1-a", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-west1-a", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-west1-a", 1, possibleNetworks[0]),
			generateVMConfig("project", "us-west1-a", 1, possibleNetworks[1]),
		}
		configPaths := writeConfigs(t.TempDir(), configs...)

		parseCfgFiles("project", configPaths, possibleRegions, quotasPerRegion, quotasPerNetwork)

		So(quotasPerNetwork[possibleNetworks[0]].used, ShouldEqual, 3)
		So(quotasPerNetwork[possibleNetworks[1]].used, ShouldEqual, 1)
	})

	// TODO: Add test coverage for IP address

	// TODO: Add test coverage for core count

	// TODO: Add test coverage for HDD and SSD quota
}
