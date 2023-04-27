package connector

import (
	"context"

	"golang.org/x/crypto/ssh"
)

type ISSHClientConnector interface {
	Connect(ctx context.Context, addr string, config *ssh.ClientConfig) (*ssh.Client, error)
}
