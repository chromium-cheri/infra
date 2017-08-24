package buildstatus

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/luci/grpc/prpc"
	milo "go.chromium.org/luci/milo/api/proto"
	"go.chromium.org/luci/server/auth"

	buildbot "infra/monitoring/messages"
)

// GetBuildInfo gets the details about a specifc buildbot build via milo.
//
// From the buildURL a master, builder and build number are extracted and used
// to ask milo for the build's json.
//
// A client with the appropriate authorization is expected in the parameter c.
//
// The response is then unmarshaled using the (very thorough) structs already
// defined in infra/monitoring/messages.
func GetBuildInfo(ctx context.Context, c milo.BuildbotClient, buildURL string) (*buildbot.Build, error) {
	m, b, n, err := parseBuildURL(buildURL)
	if err != nil {
		return nil, err
	}

	req := &milo.BuildbotBuildRequest{Master: m, Builder: b, BuildNum: n}
	resp, err := c.GetBuildbotBuildJSON(ctx, req)
	if err != nil {
		return nil, err
	}

	bi := &buildbot.Build{}
	if err = json.Unmarshal(resp.Data, bi); err != nil {
		return nil, err
	}
	return bi, nil
}

// GetBuildbotClient creates prpc client ready to talk to milo.
func GetBuildbotClient(ctx context.Context) (milo.BuildbotClient, error) {
	// TODO(robertocn): Move this (or something apropos) to luci/milo/api.
	authTransport, err := auth.GetRPCTransport(ctx, auth.AsUser)
	if err != nil {
		return nil, err
	}
	options := prpc.DefaultOptions()
	return milo.NewBuildbotPRPCClient(&prpc.Client{
		Host:    "luci-milo.appspot.com",
		C:       &http.Client{Transport: authTransport},
		Options: options,
	}), nil
}

// parseBuildURL obtains master, builder and build number from the build url.
func parseBuildURL(rawURL string) (string, string, int64, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", 0, err
	}
	// assume a path like: /p/<master>/builders/<builder>/builds/<number>
	// so if we split by '/', master will be parts[2], builder parts[4] and number parts[6]
	parts := strings.Split(u.Path, "/")
	master, builder := parts[2], parts[4]
	buildNumber, err := strconv.Atoi(parts[6])
	if err != nil {
		return "", "", 0, err
	}
	return master, builder, int64(buildNumber), nil
}
