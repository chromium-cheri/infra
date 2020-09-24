package cloudtasks

// Package cloudtasksmodule provides a client interface for GCP's Cloud Tasks API.
// - Standard configuration to specify the service address, rpc deadlines etc.
//   - TODO: Auth, Retries, Throttling etc?
// - Can be used to connect to production, local dev or in-memory test doubles as the backend.
import (
	"context"
	"flag"
	//"fmt"

	"infra/libs/cloudclients"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
)

var (
	cloudTasksAddress   = flag.String("cloudtasks_address", "", "Address for cloudtasks service.")
	cloudTasksTimeoutMs = flag.Int("cloudtasks_timeout_ms", 30*1000, "Default cloudtasks rpc timeout in milliseconds.")
)

// Config describes the client configuration for cloudtasks.
type Config struct {
	*cloudclients.Config
}

// ConfigFromFlags returns a configuration populated by command line flag values.
// Should this take flags as a parameter, or just refer to its own package-local flag vars?
// The idiomatic Go advice IIRC is to only have flags declared in your main package, and
// pass them as values to everything else that may need them.
func ConfigFromFlags() *Config {
	ret := &Config{
		&cloudclients.Config{
			Address:          *cloudTasksAddress,
			DefaultTimeoutMs: *cloudTasksTimeoutMs,
		},
	}
	return ret
}

// NewClient returns a cloudtasks Client according to Config settings.
func (c *Config) NewClient(ctx context.Context) (*cloudtasks.Client, error) {
	client, err := cloudtasks.NewClient(ctx,
		append(c.DefaultClientOptions(),
			// TODO: replace this with actual auth.
			option.WithoutAuthentication(),
			option.WithGRPCDialOption(
				grpc.WithInsecure(),
			))...,
	)
	return client, err
}
