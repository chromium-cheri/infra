// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package inv provides option to build connection to Inventory server service.
package cmds

import (
	"context"
	"fmt"
	"log"

	"github.com/gogo/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

const (
	inventoryServicePort = ":1485"
)

// InventoryService represents an InventoryServiceClient and the connection it uses
type InventoryService struct {
	Client labapi.InventoryServiceClient
	conn   *grpc.ClientConn
}

// NewClient initialize and return new client to work with Inventory server service.
func NewClient() (*InventoryService, error) {
	conn, err := grpc.Dial(inventoryServicePort, grpc.WithInsecure())
	if err != nil {
		return nil, errors.Annotate(err, "Dial").Err()
	}

	cl := labapi.NewInventoryServiceClient(conn)

	return &InventoryService{
		Client: cl,
		conn:   conn,
	}, nil
}

// Close client cleans up resources associated with InventoryService
func CloseClient(invServ *InventoryService) error {
	// Make it safe to closeClient() more than once
	if invServ.Client == nil {
		return nil
	}
	err := invServ.conn.Close()
	invServ.Client = nil
	return err
}

// getDUTTopology fetches the DUT topology from the inventory server
func GetDUTTopology(ctx context.Context, hostname string) (*labapi.DutTopology, error) {
	invService, err := NewClient()
	if err != nil {
		return nil, errors.Annotate(err, "Start InventoryServer client").Err()
	}
	dutid := &labapi.DutTopology_Id{Value: hostname}
	stream, err := invService.Client.GetDutTopology(ctx, &labapi.GetDutTopologyRequest{Id: dutid})
	if err != nil {
		return nil, errors.Annotate(err, "InventoryServer.GetDutTopology").Err()
	}
	response := &labapi.GetDutTopologyResponse{}
	err = stream.RecvMsg(response)
	if err != nil {
		return nil, errors.Annotate(err, "InventoryServer get response").Err()
	}
	CloseClient(invService)
	return response.GetSuccess().DutTopology, nil
}

func callingDutTOpo(ctx context.Context, hostname string) {
	labDutTopo, err := GetDUTTopology(ctx, hostname)
	// Output labDutTopo to stdout during development
	log.Printf(proto.MarshalTextString(labDutTopo))
	if err != nil {
		// Output error to stdout during testing
		fmt.Println("Error getting DUT topology: ", err.Error())
		//return nil, nil, errors.Annotate(err, "get dut topology").Err()
	}
}
