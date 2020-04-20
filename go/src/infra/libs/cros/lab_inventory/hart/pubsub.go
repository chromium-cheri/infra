// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hart

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	fleet "infra/libs/fleet/protos/go"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
)

var projectID string = "hardware-request-tracker"
var topicID string = "assetInfoRequest"
var subID string = "AssetInfo"

// Hart is a reference to PubSub connection
type Hart struct {
	client *pubsub.Client
	topic  *pubsub.Topic
}

// New creates a new Hart instance
func New(ctx context.Context) (*Hart, error) {
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("pubsub.NewClient: %v", err)
	}
	topic := client.Topic(topicID)
	return &Hart{
		topic:  topic,
		client: client,
	}, nil
}

// Publish a message to the topic in Hart, Blocks until ack.
func (h *Hart) publish(ctx context.Context, msg proto.Message) (serverID string, err error) {
	data, err := proto.Marshal(msg)
	if err != nil {
		return "", err
	}
	result := h.topic.Publish(ctx, &pubsub.Message{
		Data: data,
	})

	//Blocking until the result is returned
	serverID, err = result.Get(ctx)
	return
}

// Returns mac-addresses for the ids requested
func (h *Hart) subscribeForMacAddresses(ctx context.Context, ids []string) (map[string]string, error) {
	/* As PubSub is not really made for RPC and the intention here is
	* to implement an RPC over it. A subscription will result in getting
	* all responses (See: https://cloud.google.com/pubsub/docs/overview)
	* that are currently available. Which means we have to check if the
	* response is meant for the request sent, which is being done by
	* verifying that the response includes all the assetIDs that were
	* requested. It is also important that the call to subscribe be made
	* as soon as request is published on a topic. Otherwise, it might lead
	* to race conditions.
	 */
	var mu sync.Mutex
	res := make(map[string]string) // Map of assetTag:MacAddress
	sort.Strings(ids)
	sub := h.client.Subscription(subID)
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err := sub.Receive(cctx, func(ctx context.Context, m *pubsub.Message) {
		var response fleet.AssetInfoResponse
		perr := proto.Unmarshal(m.Data, &response)
		m.Ack()
		if perr == nil {
			// Collect all the asset tags in the response
			resIDs := response.MissingAssetTags
			resIDs = append(resIDs, response.FailedAssetTags...)
			for _, a := range response.Assets {
				resIDs = append(resIDs, a.AssetTag)
			}
			// Check if the asset tags match the ones requested
			fullResponse := true
			if len(resIDs) == len(ids) {
				sort.Strings(resIDs)
				for idx, a := range resIDs {
					if ids[idx] != a {
						fullResponse = false
						break
					}
				}
			} else {
				fullResponse = false
			}
			if fullResponse {
				mu.Lock()
				for _, a := range response.Assets {
					res[a.AssetTag] = a.EthernetMacAddress
				}
				mu.Unlock()
				cancel()
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// GetAssetMacAddresses is a blocking call to HaRT API. Returns a map of asset
// tags to its hardware ethernet mac address.
func (h *Hart) GetAssetMacAddresses(ctx context.Context, ids []string) (map[string]string, error) {
	_, err := h.publish(ctx, &fleet.AssetInfoRequest{
		AssetTags: ids,
	})
	if err != nil {
		return nil, err
	}
	return h.subscribeForMacAddresses(ctx, ids)
}
