// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type Endpoint struct {
	Host string
	Port int
}

func (endpoint *Endpoint) String() string {
	return fmt.Sprintf("%s:%d", endpoint.Host, endpoint.Port)
}

func publicKeyFile(keyfile string) (ssh.AuthMethod, error) {
	key, err := ioutil.ReadFile(keyfile)
	if err != nil {
		return nil, fmt.Errorf("read ssh key: %s", err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("read ssh key %s: %s", keyfile, err)
	}
	return ssh.PublicKeys(signer), nil
}

var dutEndpoint = Endpoint{
	Host: "chromeos1-row2-rack5-host1.cros",
	Port: 22,
}

var dutRemoteEndpoint = Endpoint{
	Host: "localhost",
	Port: 0,
}

func SetUpReverseTunnel() (string, int32) {

	// refer to https://godoc.org/golang.org/x/crypto/ssh for other authentication types
	sshConfig := &ssh.ClientConfig{
		// SSH connection username
		User: "root",
		// We don't care about the host key for DUTs.
		// Attackers intercepting our connections to DUTs is not part
		// of our attack profile.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	m, err := publicKeyFile("/usr/local/google/home/sanikak/.ssh/testing_rsa")
	if err != nil {
		fmt.Println(err)
	}
	sshConfig.Auth = []ssh.AuthMethod{m}

	if err != nil {
		fmt.Println(err)
	}

	// Connect to SSH remote server using serverEndpoint
	dutConn, err := ssh.Dial("tcp", dutEndpoint.String(), sshConfig)
	if err != nil {
		log.Fatalln(fmt.Printf("Dial into DUT error: %s", err))
	}

	// Listen on remote server port
	listener, err := dutConn.Listen("tcp", dutRemoteEndpoint.String())
	if err != nil {
		log.Fatalln(fmt.Printf("Listen open port ON DUT error: %s", err))
	}
	defer listener.Close()
	fmt.Println("HERE")
	splitStr := strings.Split(listener.Addr().String(), ":")
	listenAddr := splitStr[0]
	listenPort, _ := strconv.Atoi(splitStr[1])
	return listenAddr, int32(listenPort)
}
