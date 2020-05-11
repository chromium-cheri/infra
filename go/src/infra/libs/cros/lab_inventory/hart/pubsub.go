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
	"sync"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	fleet "infra/libs/fleet/protos/go"

	"infra/libs/cros/lab_inventory/datastore"
)

var instance *Hart // Instance of HaRT
var once sync.Once

// Hart is a reference to PubSub connection
type Hart struct {
	client         *pubsub.Client
	topic          *pubsub.Topic
	ProjectID      string
	TopicID        string
	SubscriptionID string
}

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

// InitInstance initializes an instance of Hart.
func InitInstance(ctx context.Context, proj, top string) error {
	var hart *Hart
	if instance == nil && proj != "" && top != "" {
		client, err := pubsub.NewClient(ctx, proj)
		if err != nil {
			return fmt.Errorf("pubsub.NewClient: %v", err)
		}
		topic := client.Topic(top)
		hart = &Hart{
			client:    client,
			topic:     topic,
			ProjectID: proj,
			TopicID:   top,
		}
	} else if instance != nil {
		return errors.Reason("HaRT initialized previously").Err()
	} else {
		return errors.Reason("Failed to initialize HaRT with %v, %v",
			proj, top).Err()
	}
	once.Do(func() {
		instance = hart
	})
	return nil
}

// SubscribeHandler handles the pubsub push responses
func SubscribeHandler(ctx context.Context, r *http.Request) {
	// Decode response
	var res PSResponse
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		logging.Errorf(ctx, "Unable to decode msg from pubsub %v", err)
	}

	//Decode payload
	data, err := base64.StdEncoding.DecodeString(res.Msg.Data)
	if err != nil {
		logging.Errorf(ctx, "Unable to decode data from pubsub %v", err)
	}

	var response fleet.AssetInfoResponse
	perr := proto.Unmarshal(data, &response)
	if perr == nil {
		if response.GetRequestStatus() == fleet.RequestStatus_SUCCESS {
			logging.Infof(ctx, "Add %v AssetInfo to ds", response)
			datastore.AddAssetInfo(ctx, response.GetAssets())
		}
	}
}

// publish a message to the topic in Hart, Blocks until ack.
func (h *Hart) publish(ctx context.Context, ids []string) (serverID string, err error) {
	msg := &fleet.AssetInfoRequest{
		AssetTags: ids,
	}
	data, err := proto.Marshal(msg)
	if err != nil {
		return "", err
	}
	result := h.topic.Publish(ctx, &pubsub.Message{
		Data: data,
	})
	//Blocking until the result is returned
	return result.Get(ctx)
}

// SyncAssetInfoFromHaRT publishes the request for the ids to be synced.
// Returns server id response and error.
func SyncAssetInfoFromHaRT(ctx context.Context, ids []string) (string, error) {
	if instance == nil {
		return "", errors.Reason("HaRT PubSub not initialized").Err()
	}
	return instance.publish(ctx, ids)
}
