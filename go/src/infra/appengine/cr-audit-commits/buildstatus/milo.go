package buildstatus

import (
	"net/http"
	"net/url"
	"strconv"

	"infra/monitoring/client"
	"infra/monitoring/messages"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/urlfetch"
	"go.chromium.org/luci/server/auth"
)

func setTransport(ctx context.Context) (context.Context, error) {
	transport, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	return urlfetch.Set(ctx, transport)
}

func GetChanges(ctx context.Context, m, b, n string) ([]string, error) {
	ctx = setTransport(ctx)
	milo := client.GetMilo(ctx)
	build, err := milo.Build(ctx, messages.MasterLocation{(url.Parse(m))}, b, strconv.Atoi(n))
	if err != nil {
		return nil, err
	}
	return build.SourceStamp.Changes, nil
}
