// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hart

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/logging"
	fleet "infra/libs/fleet/protos/go"

	"infra/libs/cros/lab_inventory/datastore"
)

// PSResponse helps to  unmarshall json data sent from pubsub
type PSResponse struct {
	Msg PSMessage `json:"message"`
	Sub string    `json:"subscription"`
}

// PSMessage helps to  unmarshall json data sent from pubsub
type PSMessage struct {
	Data      string `json:"data"`
	MessageID string `json:"messageId"`
}

// PushHandler handles the pubsub push responses
func PushHandler(ctx context.Context, r *http.Request) {
	// Decode response
	var res PSResponse
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		logging.Errorf(ctx, "Unable to decode msg from pubsub %v", err)
		return
	}

	//Decode payload
	data, err := base64.StdEncoding.DecodeString(res.Msg.Data)
	if err != nil {
		logging.Errorf(ctx, "Unable to decode data from pubsub %v", err)
		return
	}

	var response fleet.AssetInfoResponse
	perr := proto.Unmarshal(data, &response)
	if perr == nil {
		if response.GetRequestStatus() == fleet.RequestStatus_SUCCESS {
			datastore.AddAssetInfo(ctx, response.GetAssets())
		}
	}
}

// publish a message to the topic in Hart, Blocks until ack.
func publish(ctx context.Context, topic *pubsub.Topic, ids []string) (serverID string, err error) {
	msg := &fleet.AssetInfoRequest{
		AssetTags: ids,
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return "", err
	}
	result := topic.Publish(ctx, &pubsub.Message{
		Data: data,
	})
	//Blocking until the result is returned
	return result.Get(ctx)
}

// SyncAssetInfoFromHaRT publishes the request for the ids to be synced.
// Returns server id response and error.
func SyncAssetInfoFromHaRT(ctx context.Context, proj, topic string, ids []string) (string, error) {
	client, err := pubsub.NewClient(ctx, proj)
	if err != nil {
		return "", fmt.Errorf("pubsub.NewClient: %v", err)
	}
	top := client.Topic(topic)
	return publish(ctx, top, ids)
}
