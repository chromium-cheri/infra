package util

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"

	ufspb "infra/unifiedfleet/api/v1/models"
)

// PSRequest helps to unmarshall json data sent from pubsub
//
// The format of the data sent by PubSub is described in
// https://cloud.google.com/pubsub/docs/push?hl=en#receiving_push_messages
type PSRequest struct {
	Msg struct {
		Data      string `json:"data"`
		MessageID string `json:"messageId"`
	} `json:"message"`
	Sub string `json:"subscription"`
}

// NewPSRequest returns a PSRequest object constructed from http request
func NewPSRequest(r *http.Request) (*PSRequest, error) {
	var res PSRequest
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		return nil, err
	}
	return &res, nil
}

// DecodeMessage decodes []byte pertaining to the request
func (p *PSRequest) DecodeMessage() ([]byte, error) {
	var err error
	if data, err := base64.StdEncoding.DecodeString(p.Msg.Data); err == nil {
		return data, err
	}
	return nil, err
}

// PublishHaRTAssetInfoRequest sends a request for asset info update for given assets
func PublishHaRTAssetInfoRequest(ctx context.Context, topic *pubsub.Topic, assets []string) error {
	msg := &ufspb.AssetInfoRequest{
		AssetTags: assets,
	}
	data, e := proto.Marshal(msg)
	if e != nil {
		return errors.Annotate(e, "Failed to marshal message: %v", msg).Err()
	}
	result := topic.Publish(ctx, &pubsub.Message{
		Data: data,
	})
	// Wait until the transaction is completed
	s, e := result.Get(ctx)
	if e != nil {
		return errors.Annotate(e, "PubSub req %v failed", s).Err()
	}
	return nil
}
