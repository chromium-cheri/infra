package dut_services

import (
	"context"
	"io"
	"log"
	"testing"
	"time"

	"github.com/gliderlabs/ssh"

	cssh "golang.org/x/crypto/ssh"
	"infra/cros/satlab/satlabrpcserver/fake"
	"infra/cros/satlab/satlabrpcserver/utils"
	"infra/cros/satlab/satlabrpcserver/utils/constants"
)

func TestSSHConnectionShouldWork(t *testing.T) {
	addr := "127.0.0.1:43210"
	expectedResponse := "connect success"
	server := fake.NewFakeServer(addr, func(session ssh.Session) {
		_, err := io.WriteString(session, expectedResponse)
		if err != nil {
			log.Printf("Can't write the response to ssh client")
			return
		}
	})

	go func() {
		err := server.ListenAndServe()
		// issue: https://github.com/golang/go/issues/43722
		time.Sleep(time.Second * 5)
		if err != nil {
			// If we start server, and we get an error,
			// we don't need to test other things.
			t.Errorf("Can't listen the addr: %v", addr)
			return
		}
	}()

	t.Cleanup(func() {
		err := server.Close()
		// We can't do anything here
		// when closing the fake ssh server error.
		// Instead, we can log the error message.
		if err != nil {
			log.Printf("Can't close the fake server")
			return
		}
	})

	// Wait for ssh server bring up
	time.Sleep(time.Second * 2)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	config := cssh.ClientConfig{
		User: "fake_user",
		Auth: []cssh.AuthMethod{
			cssh.Password(fake.Password),
		},
		HostKeyCallback: cssh.InsecureIgnoreHostKey(),
		Timeout:         constants.SSHConnectionTimeout,
	}

	_, err := utils.RetrySSHConnect(ctx, addr, &config, 0, time.Second)
	if err != nil {
		t.Errorf("Can't establish ssh connection")
	}
}

func TestSSHConnectionShouldFailWhenReachContextTimeout(t *testing.T) {
	addr := "127.0.0.1:43211"
	expectedResponse := "connect success"
	server := fake.NewFakeServer(addr, func(session ssh.Session) {
		_, err := io.WriteString(session, expectedResponse)
		if err != nil {
			log.Printf("Can't write the response to ssh client")
			return
		}
	})

	go func() {
		err := server.ListenAndServe()
		// issue: https://github.com/golang/go/issues/43722
		time.Sleep(time.Second * 5)
		if err != nil {
			// If we start server, and we get an error,
			// we don't need to test other things.
			t.Errorf("Can't listen the addr: %v", addr)
			return
		}
	}()

	t.Cleanup(func() {
		err := server.Close()
		// We can't do anything here
		// when closing the fake ssh server error.
		// Instead, we can log the error message.
		if err != nil {
			log.Printf("Can't close the fake server")
			return
		}
	})

	// Wait for ssh server bring up
	time.Sleep(time.Second * 2)

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	config := cssh.ClientConfig{
		User: "fake_user",
		Auth: []cssh.AuthMethod{
			cssh.Password(fake.Password),
		},
		HostKeyCallback: cssh.InsecureIgnoreHostKey(),
		Timeout:         constants.SSHConnectionTimeout,
	}

	_, err := utils.RetrySSHConnect(ctx, addr, &config, 0, time.Second)
	if err == nil {
		t.Errorf("Should reach the context timeout")
	}
}

func TestRunCommandOnIpShouldWork(t *testing.T) {
	addr := "127.0.0.1:43212"
	expectedResponse := "connect success"
	server := fake.NewFakeServer(addr, func(session ssh.Session) {
		_, err := io.WriteString(session, expectedResponse)
		if err != nil {
			log.Printf("Can't write the response to ssh client")
			return
		}
	})

	go func() {
		err := server.ListenAndServe()
		// issue: https://github.com/golang/go/issues/43722
		time.Sleep(time.Second * 5)
		if err != nil {
			// If we start server, and we get an error,
			// we don't need to test other things.
			t.Errorf("Can't listen the addr: %v", addr)
			return
		}
	}()

	t.Cleanup(func() {
		err := server.Close()
		// We can't do anything here
		// when closing the fake ssh server error.
		// Instead, we can log the error message.
		if err != nil {
			log.Printf("Can't close the fake server")
			return
		}
	})

	// Wait for ssh server bring up
	time.Sleep(time.Second * 2)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	config := cssh.ClientConfig{
		User: "fake_user",
		Auth: []cssh.AuthMethod{
			cssh.Password(fake.Password),
		},
		HostKeyCallback: cssh.InsecureIgnoreHostKey(),
		Timeout:         constants.SSHConnectionTimeout,
	}

	dutServices := DUTServicesImpl{
		config: config,
		port:   "43212",
	}

	res, err := dutServices.RunCommandOnIP(ctx, "127.0.0.1", "echo")
	if err != nil {
		t.Errorf("Run command failed")
	}

	if res.Value != expectedResponse {
		t.Errorf("Got diff response")
	}
}
