package cloudtasks

// Package cloudtasks provides a client interface for GCP's Cloud Tasks API,
// with a standard set of options set by command line flags.
import (
	"context"
	"flag"
	"fmt"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"google.golang.org/grpc"
//	"google.golang.org/grpc/credentials/oauth"
	"google.golang.org/api/option"

	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/auth"

	"infra/libs/grpcclient"
)

var (
	cloudTasksAddress   = flag.String("cloudtasks_address", "cloudtasks.googleapis.com:443", "Address for cloudtasks service.")
	cloudTasksTimeoutMs = flag.Int("cloudtasks_timeout_ms", 25*1000, "Default cloudtasks rpc timeout in milliseconds.")
)

// Config describes the client configuration for cloudtasks.
type Config struct {
	*grpcclient.Config
}

// ConfigFromFlags returns a configuration populated by command line flag values.
// Should this take flags as a parameter, or just refer to its own package-local flag vars?
// The idiomatic Go advice IIRC is to only have flags declared in your main package, and
// pass them as values to everything else that may need them.
func ConfigFromFlags() *Config {
	ret := &Config{
		&grpcclient.Config{
			Address:          *cloudTasksAddress,
			DefaultTimeoutMs: *cloudTasksTimeoutMs,
		},
	}
	return ret
}

// NewClient returns a cloudtasks Client according to Config settings.
func (c *Config) NewClient(ctx context.Context) (*cloudtasks.Client, error) {
	creds, err := auth.GetPerRPCCredentials(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return nil, err
	}

	client, err := cloudtasks.NewClient(ctx,
		append(c.DefaultClientOptions(),
			// TODO: replace this with actual auth.
			//option.WithoutAuthentication(),
			option.WithGRPCDialOption(
				//grpc.WithInsecure(),
				grpc.WithPerRPCCredentials(creds),
			),
		)...,
	)
	return client, err
}


// luci/server/module details

func NewModuleFromFlags() module.Module {
	return ConfigFromFlags()
}

func (c *Config) Name() string {
	return fmt.Sprintf("cloudtasks client: %s", c.Address)
}

func (c *Config) Initialize(ctx context.Context, host module.Host, opts module.HostOptions) (context.Context, error) {
	// Should this initialize a new *cloudtasks.Client?  It has all the necessary bits, presumably.
	// If auth etc has been initialized prior to this call it should be good to go.
	return ctx, nil
}
