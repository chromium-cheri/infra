// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"sort"

	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

// an ipCallback is a function that takes an ip and returns whether to keep going and what the error is.
// It is used to iterate over IPs.
type ipCallback = func(ip *ufspb.IP) (keepGoing bool, err error)

// runFreeIPs runs an ipCallback over all the unassigned IPs in a vlan.
//
// Note that there are two kinds of unassigned IPs in a vlan, one of them has an explicit IPEntity object inside datastore
// that is not reserved and not occupied. The other kind doesn't exist (i.e. that particular IP has no corresponding datastore entity).
// It used to be the case that every possible IP in a vlan, whether assigned or unassigned, always got an IPEntity from the moment
// the vlan was created right up until it got deleted.
//
// At some point, though, we decided to start supporting large vlans for which it would be impractical to preallocate all the IPs.
//
// That's where this two-phase function comes from. We first try to find an unassigned-but-existent vlan inside datastore and then
// return that.
// However, in cases where there are no unassigned-but-existent vlans, we don't give up. We instead precompute all the possible IPs,
// put them in a map, remove entries that already exist from the map, and then pick arbitrary IPs.
//
// This method is also deterministic. It uses a map internally, but we iterate over its keys in sorted order.
func runFreeIPs(ctx context.Context, vlanName string, cb ipCallback) error {
	explicitFreeIPQuery := datastore.NewQuery(configuration.IPKind).FirestoreMode(true).Eq("vlan", vlanName).Eq("occupied", false).Eq("reserve", false)
	checkFreeSpaces := true
	if err := datastore.Run(ctx, explicitFreeIPQuery, func(entity *configuration.IPEntity) error {
		e, err := entity.GetProto()
		if err != nil {
			return fmt.Errorf("err encountered while parsing proto: %w", err)
		}
		keepGoing, err := cb(e.(*ufspb.IP))
		switch {
		case !keepGoing:
			checkFreeSpaces = false
			return datastore.Stop
		case err != nil:
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	if !checkFreeSpaces {
		return nil
	}
	allIPs := make(map[uint32]bool)
	vlan, err := GetVlan(ctx, vlanName)
	if err != nil {
		return err
	}
	startFreeIP, err := util.IPv4StrToInt(vlan.GetFreeStartIpv4Str())
	if err != nil {
		return err
	}
	endFreeIP, err := util.IPv4StrToInt(vlan.GetFreeEndIpv4Str())
	if err != nil {
		return err
	}
	pastEndFreeIP := 1 + endFreeIP
	util.Uint32Iter(startFreeIP, pastEndFreeIP, func(_ int, item uint32) error {
		allIPs[item] = true
		return nil
	})

	allIPsQuery := datastore.NewQuery(configuration.IPKind).FirestoreMode(true).Eq("vlan", vlanName)
	if err := datastore.Run(ctx, allIPsQuery, func(entity *configuration.IPEntity) {
		delete(allIPs, entity.IPv4)
	}); err != nil {
		return err
	}

	sortedIPs := []uint32{}
	for k := range allIPs {
		sortedIPs = append(sortedIPs, k)
	}
	sort.Slice(sortedIPs, func(i, j int) bool { return sortedIPs[i] < sortedIPs[j] })

	for _, k := range sortedIPs {
		e := &ufspb.IP{
			Vlan:    vlanName,
			Ipv4:    k,
			Ipv4Str: util.IPv4IntToStr(k),
		}
		keepGoing, err := cb(e)
		if err != nil {
			return err
		}
		if !keepGoing {
			return nil
		}
	}
	return nil
}

// get a number of free IPs.
func getFreeIP(ctx context.Context, vlanName string, pageSize int) ([]*ufspb.IP, error) {
	var out []*ufspb.IP
	err := runFreeIPs(ctx, vlanName, func(ip *ufspb.IP) (bool, error) {
		if len(out) >= pageSize {
			return false, nil
		}
		out = append(out, ip)
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
