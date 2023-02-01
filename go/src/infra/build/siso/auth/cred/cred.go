// Package cred provides grpc/api credentials.
package cred

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"

	log "github.com/golang/glog"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/oauth"
)

// Cred is a credential.
type Cred struct {
	cred        credentials.PerRPCCredentials
	tokenSource oauth2.TokenSource
}

// Default is a default credential.
var Default Cred

// New creates a credential by name.
// if name starts with `access_token:`, it will use the token.
// if name starts with `gcloud:`, it will use gcloud account.
// if name is empty or "application_default", it will use the application
// default credential.
// if name is `none`, it will not use any credential.
func New(ctx context.Context, name string) (Cred, error) {
	switch {
	case strings.HasPrefix(name, "access_token:"):
		accessToken := strings.TrimPrefix(name, "access_token:")
		ts := oauth2.StaticTokenSource(&oauth2.Token{
			AccessToken: accessToken,
			TokenType:   "Bearer",
		})
		log.Infof("use static access_token")
		return Cred{
			cred: oauth.TokenSource{
				TokenSource: ts,
			},
			tokenSource: ts,
		}, nil
	case strings.HasPrefix(name, "gcloud:"):
		// doesn't work?
		// https://github.com/golang/oauth2/issues/300
		accountName := strings.TrimPrefix(name, "gcloud:")
		sc, err := google.NewSDKConfig(accountName)
		if err != nil {
			return Cred{}, err
		}
		ts := sc.TokenSource(ctx)
		log.Infof("use gcloud:%s account", accountName)
		return Cred{
			cred: oauth.TokenSource{
				TokenSource: ts,
			},
			tokenSource: ts,
		}, nil
	case name == "" || name == "application_default":
		// cloud-build-service?
		cred, err := oauth.NewApplicationDefault(ctx, "https://www.googleapis.com/auth/cloud-platform")
		if err != nil {
			return Cred{}, err
		}
		log.Infof("use application_default")
		return Cred{
			cred: cred,
		}, nil
	case name == "none":
		return Cred{}, nil
	default:
		return Cred{}, fmt.Errorf("unknown cred: %q", name)
	}
}

// GRPCDialOptions returns grpc's dial options to use the credential.
func (c Cred) GRPCDialOptions() []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithPerRPCCredentials(c.cred),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
	}
}

// ClientOptions returns googleapi's client options to use the credential.
func (c Cred) ClientOptions() []option.ClientOption {
	if c.tokenSource == nil {
		return nil
	}
	return []option.ClientOption{
		option.WithTokenSource(c.tokenSource),
	}
}
