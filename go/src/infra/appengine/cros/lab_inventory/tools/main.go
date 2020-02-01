// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"fmt"
	"github.com/golang/protobuf/jsonpb"
	dev_proto "go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/luci/common/errors"
	"infra/libs/skylab/inventory"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatal(err)
	}
}

func innerMain() error {
	cmd := os.Args[1]
	inventoryDir := os.Args[2]

	fmt.Println("get inventory")
	os.Chdir(inventoryDir)
	var labduts []*inventory.Lab
	_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() && strings.HasPrefix(path, "chromeos") {
			if dut, err := getDutData(path); err != nil {
				log.Print("Failed: ", path)
			} else {
				labduts = append(labduts, dut)
			}
		}
		return nil
	})
	var duts []*inventory.DeviceUnderTest
	for _, oldlab := range labduts {
		for _, olddut := range oldlab.GetDuts() {
			duts = append(duts, olddut)
		}
	}

	switch cmd {
	case "check-dc":
		dcPath := os.Args[3]
		deviceConfigs, err := getDeviceConfig(dcPath)
		if err != nil {
			return err
		}
		checkMissingDC(duts, deviceConfigs)
	case "dump-manufacturing":
		dumpMC(duts)
	}

	return nil
}

func getDutData(path string) (*inventory.Lab, error) {
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", path).Err()
	}
	lab := inventory.Lab{}
	if err := inventory.LoadLabFromString(string(b), &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory %s", path).Err()
	}
	return &lab, nil
}

func getDeviceConfig(path string) (map[string]*dev_proto.Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	unmarshaler := jsonpb.Unmarshaler{AllowUnknownFields: true}
	allConfigs := dev_proto.AllConfigs{}
	err = unmarshaler.Unmarshal(bytes.NewReader([]byte(data)), &allConfigs)
	if err != nil {
		return nil, errors.Annotate(err, "fail to unmarshal device config").Err()
	}
	deviceConfigs := make(map[string]*dev_proto.Config, 0)
	for _, c := range allConfigs.Configs {
		id := getIDForDeviceConfig(c)
		if _, found := deviceConfigs[id]; found {
			fmt.Printf("found duplicated id: %s\n", id)
		} else {
			deviceConfigs[id] = c
		}
	}
	return deviceConfigs, nil
}

func getIDForDeviceConfig(dc *dev_proto.Config) string {
	return strings.Join([]string{
		strings.ToLower(dc.GetId().GetPlatformId().GetValue()),
		strings.ToLower(dc.GetId().GetModelId().GetValue()),
		strings.ToLower(dc.GetId().GetVariantId().GetValue()),
	}, ".")
}
