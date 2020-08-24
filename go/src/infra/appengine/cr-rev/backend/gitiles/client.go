package gitiles

import (
	"context"
	"fmt"
	"net/http"

	"go.chromium.org/luci/common/api/gitiles"
	gitilesProto "go.chromium.org/luci/common/proto/gitiles"
)

var clientKey = "gitiles.client"

// GetClient returns gitilesClient from context. If not set, it initializes a
// new REST client each time.
func GetClient(ctx context.Context, host string) (gitilesProto.GitilesClient, error) {
	if v := ctx.Value(&clientKey); v != nil {
		c, ok := v.(gitilesProto.GitilesClient)
		if !ok {
			panic(fmt.Sprintf("Expected gitilesProto.GitilesClient in context, received %T", v))
		}
		return c, nil
	}

	fullHost := fmt.Sprintf("%s.googlesource.com", host)
	c, err := gitiles.NewRESTClient(&http.Client{}, fullHost, false)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", "couldn't initialize Gitiles REST client", err)
	}
	return c, err
}

// SetClient stores gitilesClient in context. Useful for unit testing.
func SetClient(ctx context.Context, client gitilesProto.GitilesClient) context.Context {
	return context.WithValue(ctx, &clientKey, client)
}
