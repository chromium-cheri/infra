package api

import (
	bbproto "go.chromium.org/luci/buildbucket/proto"
)

// DUTInfo contains details about the physical lab setup and machine of a
// particular DUT.
type DUTInfo struct {
	// The DUT's hostname.
	Hostname string `json:"Hostname,omitempty"`
}

type LeaseInfo struct {
	// The dut_leaser Buildbucket build.
	Build *bbproto.Build `json:"Build,omitempty"`
	// Information about the leased DUT.
	DUT *DUTInfo `json:"DUT,omitempty"`
}

type LeaseInfoList struct {
	Leases []*LeaseInfo `protobuf:"bytes,1,rep,name=Leases,proto3" json:"Leases,omitempty"`
}
