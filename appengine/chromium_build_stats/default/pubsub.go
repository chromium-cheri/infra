// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package chromiumbuildstats

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"cloud.google.com/go/storage"
	pubsub "google.golang.org/api/pubsub/v1"

	"appengine"
)

type Resp struct {
	pubsub.PubsubMessage `json:"message"`
}

func init() {
	http.Handle("/pubsub", http.StripPrefix("/pubsub", http.HandlerFunc(pubsubHandler)))
}

func pubsubHandler(w http.ResponseWriter, req *http.Request) {
	ctx := appengine.NewContext(req)
	body, err := ioutil.ReadAll(req.Body)
	if err != nil {
		ctx.Errorf("Failed to read body request: %v", err)
		return
	}
	ctx.Infof("response : %v ", string(body))

	resp := Resp{}
	if err := json.Unmarshal(body, &resp); err != nil {
		fmt.Errorf("failed to decode json: %v", err)
		return
	}

	ctx.Infof("pub/sub message response: %v", resp.PubsubMessage.Attributes)
	// when GCS file event is not create event type
	if resp.PubsubMessage.Attributes["eventType"] != storage.ObjectFinalizeEvent {
		ctx.Infof("not create event: %v", resp.PubsubMessage.Attributes["eventType"])
		fmt.Fprintln(w, "Object is not create!")
		return
	}

	filename := resp.PubsubMessage.Attributes["objectId"]
	bucketId := resp.PubsubMessage.Attributes["bucketId"]
	ctx.Infof("objectId: %v, bucketId: %v", filename, bucketId)
	ctx.Infof("pub/sub ok!")

}
