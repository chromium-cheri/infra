package fake

import (
	"github.com/gliderlabs/ssh"
)

const (
	Password = "fake_password"
)

// SSHServer the object fake ssh server
type SSHServer struct {
	server *ssh.Server
}

// NewFakeServer create a fake ssh server
func NewFakeServer(addr string, handler ssh.Handler) *SSHServer {
	server := ssh.Server{
		Addr:    addr,
		Handler: handler,
		PasswordHandler: func(ctx ssh.Context, password string) bool {
			return password == Password
		},
	}

	return &SSHServer{
		server: &server,
	}
}

// ListenAndServe listens on the TCP network address srv.Addr
func (s *SSHServer) ListenAndServe() error {
	return s.server.ListenAndServe()
}

// Close the ssh server, if there is error, returns it.
func (s *SSHServer) Close() error {
	return s.server.Close()
}
