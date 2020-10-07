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
	occupied := 0
	for _, v := range vlans {
		if !util.IsInBrowserZone(v.GetName()) {
			continue
		}
		count++
		fmt.Println("Handling ", count, "th vlan ", v.GetName())
		ips, l, freeStartIP, freeEndIP, err := util.ParseVlan(v.GetName(), v.GetVlanAddress(), v.GetFreeStartIpv4Str(), v.GetFreeEndIpv4Str())
		if err != nil {
			return err
		}
		fmt.Printf("Vlan %s: %d (old) vs %d (new)\n", v.GetName(), v.GetCapacityIp(), l)
		v.CapacityIp = int32(l)
		v.FreeStartIpv4Str = freeStartIP
		v.FreeEndIpv4Str = freeEndIP
		_, err = configuration.BatchUpdateVlans(ctx, []*ufspb.Vlan{v})
		if err != nil {
			return err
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
		toUpdate := make([]*ufspb.IP, 0)
		for _, ip := range oldIPs {
			if parsedIP, ok := ipMaps[ip.GetIpv4Str()]; !ok {
				fmt.Printf("ip %s is not belonging to vlan %s\n", ip.GetIpv4Str(), v.GetName())
			} else {
				if ip.Reserve != parsedIP.GetReserve() {
					fmt.Printf("ip %s reserve changes from %t to %t\n", ip.GetIpv4Str(), ip.Reserve, parsedIP.GetReserve())
				}
				ip.Reserve = parsedIP.GetReserve()
			}
			toUpdate = append(toUpdate, ip)
			oldIPMaps[ip.GetIpv4Str()] = ip
		}
		for k, ip := range ipMaps {
			if _, ok := oldIPMaps[k]; !ok {
				if ip.Occupied {
					occupied++
				}
				toUpdate = append(toUpdate, ip)
			}
		}
		for _, ip := range toUpdate {
			if ip.Occupied {
				occupied++
			}
			//fmt.Println(ip)
		}
		if _, err := configuration.BatchUpdateIPs(ctx, toUpdate); err != nil {
			return err
		}
		fmt.Printf("Update %d ips\n", len(toUpdate))
		// if count >= 2 {
		// 	break
		// }
	}
	fmt.Println("Finish occupied cleanup: ", count, " occupied: ", occupied)
	return nil
}
