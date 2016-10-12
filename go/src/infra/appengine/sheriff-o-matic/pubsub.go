package som

import (
	"bytes"
	"compress/zlib"
	"encoding/json"

	"infra/monitoring/messages"
	sompubsub "infra/monitoring/pubsubalerts"

	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"
)

var (
	handler = &sompubsub.BuildHandler{Store: sompubsub.NewInMemAlertStore()}
)

// This is what we get from the Data field of the pubsub push request body.
type buildMasterMsg struct {
	Master *messages.BuildExtract `json:"master"`
	Builds []*messages.Build      `json:"builds"`
}

type pushRequest struct {
	Message struct {
		Attributes map[string]string
		Data       []byte
		ID         string `json:"message_id"`
	}
	Subscription string
}

func postMiloPubSubHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	logging.Debugf(c, "Got milo pubsub message: %v", r)
	msg := &pushRequest{}
	if err := json.NewDecoder(r.Body).Decode(msg); err != nil {
		errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("Could not decode body: %v", err))
		return
	}

	reader, err := zlib.NewReader(bytes.NewReader(msg.Data))
	if err != nil {
		log.Fatalf("zlib decoding: %v", err)
		m.Done(false)
		break
	}
	dec := json.NewDecoder(reader)
	extract := buildMasterMsg{}
	if err = dec.Decode(&extract); err != nil {
		errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("Could not decode build extract: %v", err))
		return
	}
	for _, b := range extract.Builds {
		if err := handler.HandleBuild(b); err != nil {
			errStatus(c, w, http.StatusBadRequest, fmt.Sprintf("Could not handle build extract: %v", err))
			return
		}
	}

	w.Write([]byte("ok"))
}
