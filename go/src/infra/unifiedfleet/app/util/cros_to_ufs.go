// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"fmt"
	"net"
	"regexp"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/timestamp"
	lab "go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/sheets/v4"

	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsCros "infra/unifiedfleet/api/v1/proto/chromeos/lab"
)

const (
	standardLSEPrototype   = "atl-lab:standard"
	labstationLSEPrototype = "atl-lab:labstation"
	cameraLSEPrototype     = "acs-lab:camera"
	wifiLSEPrototype       = "acs-lab:wificell"
)

// ToOSMachineLSEs converts cros inventory data to UFS LSEs for ChromeOS machines.
func ToOSMachineLSEs(labConfigs []*invV2Api.ListCrosDevicesLabConfigResponse_LabConfig) []*ufspb.MachineLSE {
	lses := make([]*ufspb.MachineLSE, 0, len(labConfigs))
	for _, lc := range labConfigs {
		dut := lc.GetConfig().GetDut()
		deviceID := lc.GetConfig().GetId().GetValue()
		if dut != nil {
			lses = append(lses, DUTToLSE(dut, deviceID, lc.GetUpdatedTime()))
		} else {
			lses = append(lses, LabstationToLSE(lc.GetConfig().GetLabstation(), deviceID, lc.GetUpdatedTime()))
		}
	}
	return lses
}

// DUTToLSE converts a DUT spec to a UFS machine LSE
func DUTToLSE(dut *lab.DeviceUnderTest, deviceID string, updatedTime *timestamp.Timestamp) *ufspb.MachineLSE {
	hostname := dut.GetHostname()
	lse := &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Dut{
						Dut: copyDUT(dut),
					},
				},
			},
		},
	}
	return &ufspb.MachineLSE{
		Name:                hostname,
		MachineLsePrototype: getLSEPrototypeByLabConfig(dut),
		Hostname:            hostname,
		Machines:            []string{deviceID},
		UpdateTime:          updatedTime,
		Lse:                 lse,
	}
}

// LabstationToLSE converts a DUT spec to a UFS machine LSE
func LabstationToLSE(l *lab.Labstation, deviceID string, updatedTime *timestamp.Timestamp) *ufspb.MachineLSE {
	hostname := l.GetHostname()
	lse := &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Labstation{
						Labstation: copyLabstation(l),
					},
				},
			},
		},
	}
	return &ufspb.MachineLSE{
		Name:                hostname,
		MachineLsePrototype: getLSEPrototypeByLabConfig(nil),
		Hostname:            hostname,
		Machines:            []string{deviceID},
		UpdateTime:          updatedTime,
		Lse:                 lse,
	}
}

func copyDUT(dut *lab.DeviceUnderTest) *ufsCros.DeviceUnderTest {
	if dut == nil {
		return nil
	}
	s := proto.MarshalTextString(dut)
	var newDUT ufsCros.DeviceUnderTest
	proto.UnmarshalText(s, &newDUT)
	return &newDUT
}

func copyLabstation(l *lab.Labstation) *ufsCros.Labstation {
	if l == nil {
		return nil
	}
	s := proto.MarshalTextString(l)
	var newL ufsCros.Labstation
	proto.UnmarshalText(s, &newL)
	return &newL
}

func getLabByHostname(hostname string) ufspb.Lab {
	if strings.HasPrefix(hostname, "chromeos2") || strings.HasPrefix(hostname, "chromeos4") || strings.HasPrefix(hostname, "chromeos6") {
		return ufspb.Lab_LAB_CHROMEOS_ATLANTIS
	}
	if strings.HasPrefix(hostname, "chromeos1") {
		return ufspb.Lab_LAB_CHROMEOS_SANTIAM
	}
	// It's probably wrong as it doesn't consider other ChromeOS lab. Temporarily set all other labs to lindavista
	return ufspb.Lab_LAB_CHROMEOS_LINDAVISTA
}

func getLSEPrototypeByLabConfig(dut *lab.DeviceUnderTest) string {
	if dut == nil {
		return labstationLSEPrototype
	}
	// Only limit special LSE Prototypes to ACS lab
	if getLabByHostname(dut.GetHostname()) == ufspb.Lab_LAB_CHROMEOS_LINDAVISTA {
		if dut.GetPeripherals().GetWifi() != nil {
			return wifiLSEPrototype
		}
		if dut.GetPeripherals().GetCamerabox() {
			return cameraLSEPrototype
		}
	}
	return standardLSEPrototype
}

// GetOSMachineLSEPrototypes returns the pre-defined machine lse prototypes for ChromeOS machines.
func GetOSMachineLSEPrototypes() []*ufspb.MachineLSEPrototype {
	return []*ufspb.MachineLSEPrototype{
		{
			Name: standardLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_RPM,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: labstationLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_RPM,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: cameraLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_CAMERA,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: wifiLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_WIFICELL,
					Min:            1,
					Max:            1,
				},
			},
		},
	}
}

var dhcpdVlanRegexp = regexp.MustCompile(`subnet [0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3} netmask [0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3} {`)
var ipRegexp = regexp.MustCompile(`[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}`)
var fixedAddressRegexp = regexp.MustCompile(`fixed-address [0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3};`)
var hostNameRegexp = regexp.MustCompile(`host .*{`)
var ethernetRegexp = regexp.MustCompile(`hardware ethernet .*;`)
var macAddrRegexp = regexp.MustCompile(`([a-fA-F0-9]{2}\:){5}[a-fA-F0-9]{2}`)

// ParseOSDhcpdConf parses dhcpd.conf
func ParseOSDhcpdConf(conf string, topology map[string]*ufspb.Vlan) ([]*ufspb.Vlan, []*ufspb.IP, []*ufspb.DHCPConfig, error) {
	respIPs := make([]*ufspb.IP, 0)
	dhcps := make([]*ufspb.DHCPConfig, 0)
	dhcpsWithoutVlan := make([]*ufspb.DHCPConfig, 0)
	mismatchedVlans := make([]*ufspb.Vlan, 0)
	ipMaps := make(map[string]*ufspb.IP, 0)
	lines := strings.Split(conf, "\n")
	foundHostname := ""
	foundMacAddress := ""
	for _, line := range lines {
		if strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.Trim(line, "\r"))
		if dhcpdVlanRegexp.MatchString(line) {
			ips := ipRegexp.FindAllString(line, -1)
			subnet := ips[0]
			cidr, capacity := parseCidrBlock(subnet, ips[1])
			vlan, ok := topology[subnet]
			if ok {
				vlan.CapacityIp = int32(capacity - 2)
				if vlan.VlanAddress != cidr {
					mismatchedVlans = append(mismatchedVlans, vlan)
				}
				vlan.VlanAddress = cidr
			} else {
				vlan = &ufspb.Vlan{
					// Use subnet as part of name
					Name:        GetOSLabVlanName(subnet),
					VlanAddress: cidr,
					CapacityIp:  int32(capacity - 2),
				}
				topology[subnet] = vlan
			}
			startIP, err := ParseIPv4(subnet)
			if err != nil {
				return nil, nil, nil, errors.Reason("fail to parse subnet %s to uint32", subnet).Err()
			}
			for i := 0; i < int(vlan.CapacityIp); i++ {
				ipV4Str := ParseIPv4Int(startIP)
				ip := &ufspb.IP{
					Id:   fmt.Sprintf("%s/%s", vlan.GetName(), ipV4Str),
					Ipv4: startIP,
					Vlan: vlan.GetName(),
				}
				respIPs = append(respIPs, ip)
				ipMaps[ipV4Str] = ip
				startIP++
			}
			continue
		}
		if fixedAddressRegexp.MatchString(line) {
			ips := ipRegexp.FindAllString(line, -1)
			foundIP := ips[0]
			if foundHostname == "" {
				return nil, nil, nil, errors.Reason("no hostname for the address (%s) ", foundIP).Err()
			}
			dhcp := &ufspb.DHCPConfig{
				Hostname:   foundHostname,
				MacAddress: foundMacAddress,
				Ip:         foundIP,
			}
			foundHostname = ""
			foundMacAddress = ""
			ip, ok := ipMaps[foundIP]
			if !ok {
				dhcpsWithoutVlan = append(dhcpsWithoutVlan, dhcp)
			} else {
				ip.Occupied = true
				dhcps = append(dhcps, dhcp)
			}
		}
		if hostNameRegexp.MatchString(line) {
			res := strings.Split(strings.TrimSpace(line[0:len(line)-1]), " ")
			if len(res) != 2 {
				return nil, nil, nil, errors.Reason("wrong format of hostname (%s)", line).Err()
			}
			foundHostname = res[1]
		}
		if ethernetRegexp.MatchString(line) {
			macAddr := macAddrRegexp.FindAllString(line, -1)
			if len(macAddr) > 1 {
				return nil, nil, nil, errors.Reason("wrong format of ethernet (%s)", line).Err()
			}
			if len(macAddr) == 1 {
				foundMacAddress = macAddr[0]
			}
		}
	}
	vlans := make([]*ufspb.Vlan, 0, len(topology))
	for _, v := range topology {
		vlans = append(vlans, v)
	}
	return vlans, respIPs, dhcps, nil
}

// ParseATLTopology ...
func ParseATLTopology(data *sheets.Spreadsheet) map[string]*ufspb.Vlan {
	resp := make(map[string]*ufspb.Vlan, 0)
	header := make([]string, 0)
	for i, row := range data.Sheets[0].Data[0].RowData {
		// Skip header
		if i == 0 {
			for _, cell := range row.Values {
				header = append(header, cell.FormattedValue)
			}
			if len(header) == 0 {
				break
			}
			continue
		}

		// Skip empty line
		if row.Values[0].FormattedValue == "" {
			continue
		}
		vlan := &ufspb.Vlan{}
		addr := ""
		mask := ""
		for j, cell := range row.Values {
			if j >= len(header) {
				break
			}
			switch header[j] {
			case "Subnet Name":
				vlan.Description = cell.FormattedValue
			case "VLAN #":
				vlan.Name = GetATLLabVlanName(cell.FormattedValue)
			case "Allocated Size":
				vlan.CapacityIp = int32(*cell.EffectiveValue.NumberValue)
			case "Address":
				addr = cell.FormattedValue
				resp[cell.FormattedValue] = vlan
			case "Mask":
				mask = cell.FormattedValue
			}
			if addr != "" && mask != "" {
				fmt.Println(addr, mask)
				vlan.VlanAddress = addr + mask
			}
		}
	}
	for _, r := range resp {
		fmt.Println(r.GetName(), ", ", r.GetVlanAddress(), ", ", r.GetCapacityIp())
	}
	return resp
}

// parseCidrBlock returns a tuple of (cidr_block, capacity of this block, )
func parseCidrBlock(subnet, mask string) (string, int) {
	maskIP := net.ParseIP(mask)
	maskAddr := maskIP.To4()
	ones, sz := net.IPv4Mask(maskAddr[0], maskAddr[1], maskAddr[2], maskAddr[3]).Size()
	return fmt.Sprintf("%s/%d", subnet, ones), 1 << uint32(sz-ones)
}
