package external

import (
	"context"
	"errors"

	"go.chromium.org/luci/server/tq"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/config"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

const taskclassId = "ufs-change-pubsub"

func init() {
	tq.RegisterTaskClass(tq.TaskClass{
		ID:          taskclassId,
		Prototype:   &ufspb.EntityUpdate{},
		Kind:        tq.Transactional,
		TopicPicker: topicPicker,
		Custom:      payloadWithMetadata,
	})
}

// topicPicker gets the pubsub topic based on the realm
func topicPicker(ctx context.Context, task *tq.Task) (string, error) {
	entityUpdate := task.Payload.(*ufspb.EntityUpdate)
	switch entityUpdate.GetRealm() {
	case util.OldBrowserLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetOldBrowserLabAdminRealmTopic(), nil
	case util.BrowserLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetBrowserLabAdminRealmTopic(), nil
	case util.AtlLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAtlLabAdminRealmTopic(), nil
	case util.AtlLabChromiumAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAtlLabChromiumAdminRealmTopic(), nil
	case util.AcsLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAcsLabAdminRealmTopic(), nil
	case util.SatLabInternalUserRealm:
		return config.Get(ctx).GetChangePubSub().GetSatLabInternalUserRealmTopic(), nil
	default:
		return "", errors.New("Cannot find pubsub topic for the realm")
	}
}

// payloadWithMetadata adds an entity_type annotation for subscriber filtering
func payloadWithMetadata(ctx context.Context, m proto.Message) (*tq.CustomPayload, error) {
	entityUpdate := m.(*ufspb.EntityUpdate)
	blob, err := (protojson.MarshalOptions{Indent: "\t"}).Marshal(entityUpdate)
	if err != nil {
		return nil, err
	}
	return &tq.CustomPayload{
		Meta: map[string]string{"entity_type": entityUpdate.GetEntityType()},
		Body: blob,
	}, nil
}
