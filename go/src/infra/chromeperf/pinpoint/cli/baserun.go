package cli

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"google.golang.org/grpc/credentials"
)

type baseCommandRun struct {
	subcommands.CommandRunBase
	endpoint, oidcProvider string
	pinpointClientFactory  *pinpointClientFactory
}

func (r *baseCommandRun) RegisterDefaultFlags(p Param) {
	r.Flags.StringVar(&r.endpoint, "endpoint", p.DefaultServiceDomain, text.Doc(`
		Pinpoint API service endpoint.
	`))
	r.Flags.StringVar(&r.oidcProvider, "oidc-issuer", p.OIDCProviderURL, text.Doc(`
		OpenID Connect token provider.
	`))
}

func getFactorySettings(serviceDomain string) (*tokenCache, credentials.TransportCredentials) {
	pool, err := x509.SystemCertPool()
	if err != nil {
		log.Fatalf("Failed using system cert pool: %v", err)
	}
	cacheDir, found := os.LookupEnv("PINPOINT_CACHE_DIR")
	if !found {
		homeEnv, found := os.LookupEnv("HOME")
		if !found {
			homeEnv = os.TempDir()
		}
		cacheDir = filepath.Join(homeEnv, ".cache", "pinpoint-cli")
	}
	tCache, err := newTokenCache(cacheDir)
	if err != nil {
		log.Fatalf("Failed to create token cache: %s", err)
	}
	tlsCreds := credentials.NewTLS(&tls.Config{
		ServerName: serviceDomain,
		RootCAs:    pool,
	})
	return tCache, tlsCreds
}

func (r *baseCommandRun) initFactory(ctx context.Context) {
	// We're setting up the client factory here, so that the end commands
	// do the connection on-demand. If we ever need to support a scripting
	// interface where we allow multiple requests to be made by the runner
	// concurrently, then we're good with that scenario too.
	tCache, tlsCreds := getFactorySettings(r.endpoint)
	r.pinpointClientFactory = newPinpointClientFactory(
		fmt.Sprintf("%s:%d", r.endpoint, 443), tCache, tlsCreds)
}
