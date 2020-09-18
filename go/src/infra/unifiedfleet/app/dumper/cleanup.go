// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dumper

import (
	"context"
	"fmt"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/controller"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

func cleanUpIPs(ctx context.Context) (err error) {
	vlans, _, err := controller.ListVlans(ctx, 500, "", "", false)
	fmt.Println("Processing ", len(vlans), " vlans")
	if err != nil {
		return err
	}
	count := 0
	for _, v := range vlans {
		if !util.IsInBrowserZone(v.GetName()) {
			continue
		}
		count++
		fmt.Println("Handling ", count, "th vlan ", v.GetName())
		ips, l, err := util.ParseVlan(v.GetName(), v.GetVlanAddress())
		if err != nil {
			return err
		}
		if v.GetCapacityIp() != int32(l) {
			fmt.Printf("Vlan %s: %d (old) vs %d (new)\n", v.GetName(), v.GetCapacityIp(), l)
			v.CapacityIp = int32(l)
			_, err := configuration.BatchUpdateVlans(ctx, []*ufspb.Vlan{v})
			if err != nil {
				return err
			}
		}
		ipMaps := make(map[string]*ufspb.IP)
		for _, ip := range ips {
			ipMaps[ip.GetIpv4Str()] = ip
		}
		oldIPs, err := configuration.QueryIPByPropertyName(ctx, map[string]string{"vlan": v.GetName()})
		oldIPMaps := make(map[string]*ufspb.IP)
		if err != nil {
			return err
		}
		toDelete := make([]string, 0)
		toAdd := make([]*ufspb.IP, 0)
		for _, ip := range oldIPs {
			if _, ok := ipMaps[ip.GetIpv4Str()]; !ok {
				if ip.GetOccupied() {
					fmt.Printf("ip %s is occupied\n", ip.GetIpv4Str())
					dhcp, err := configuration.QueryDHCPConfigByPropertyName(ctx, "ipv4", ip.GetIpv4Str())
					if err != nil {
						return err
					}
					fmt.Println("occupied ", dhcp)
				} else {
					fmt.Printf("ip %s should be deleted\n", ip.GetIpv4Str())
					toDelete = append(toDelete, ip.GetId())
				}
			}
			oldIPMaps[ip.GetIpv4Str()] = ip
		}
		if err := configuration.BatchDeleteIPs(ctx, toDelete); err != nil {
			return err
		}
		for k, ip := range ipMaps {
			if _, ok := oldIPMaps[k]; !ok {
				fmt.Printf("ip %s should be added\n", k)
				toAdd = append(toAdd, ip)
			}
		}
		if _, err := configuration.BatchUpdateIPs(ctx, toAdd); err != nil {
			return err
		}
		// if count >= 3 {
		// 	break
		// }
	}
	fmt.Println("Finish occupied cleanup: ", count)
	return nil
}
