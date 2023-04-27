// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package utils

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"google.golang.org/api/iterator"

	"infra/cros/satlab/satlabrpcserver/utils/constants"
)

type Pair[T, U any] struct {
	First  T
	Second U
}

type BoardAndModelPair struct {
	Board string
	Model string
}

type SSHResult struct {
	IP    string
	Value string
	Error error
}

func Subtract[T, U any](sliceA []T, sliceB []U, compare func(a T, b U) bool) []T {
	var acc []T

	for _, a := range sliceA {
		find := false
		for _, b := range sliceB {
			if compare(a, b) {
				find = true
				break
			}
		}
		if !find {
			acc = append(acc, a)
		}
	}

	return acc
}

// Collect the iterator, and then use parser function to compose the result type.
//
// TODO Maybe we can think a better way to handle parse error.
// If the parser function get an error, it will ignore the record.
func Collect[T, U any](nextFunc func() (T, error), parser func(T) (U, error)) ([]U, error) {
	var res []U

	for {
		item, err := nextFunc()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		data, err := parser(item)
		if err != nil {
			log.Printf("Parser data failed %v", item)
			return nil, err
		}
		res = append(res, data)
	}

	return res, nil
}

// ReadSSHKey read a ssh private key file and then parse it to `ssh.Signer`
func ReadSSHKey(path string) (ssh.Signer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Can't read the ssh private key from %v", path)
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(b)
	if err != nil {
		log.Printf("Parse private key error, got %v", err)
		return nil, err
	}
	return signer, nil
}

func RetrySSHConnect(ctx context.Context, IP string, config *ssh.ClientConfig, retry int, retryDelay time.Duration) (*ssh.Client, error) {
	clientCh := make(chan *ssh.Client, 1)
	done := make(chan struct{}, 1)
	var wg sync.WaitGroup
	defer close(done)
	defer close(clientCh)
	for i := 0; i < retry+1; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client, err := ssh.Dial("tcp", IP+":"+constants.SSHPort, config)
			if err != nil {
				log.Printf("Can't create a ssh client %v", err)
				return
			}

			// As the ssh.Dial is a blocking operation
			// If the context is done or some channel has
			// already returned the client. It shouldn't
			// send the client back again. as the client
			// channel is closed.
			select {
			case <-ctx.Done():
				err := client.Close()
				if err != nil {
					// we can't do anything here. log the err message
					log.Printf("Can't close the ssh connection %v", err)
				}
				return
			case <-done:
				err := client.Close()
				if err != nil {
					// we can't do anything here. log the err message
					log.Printf("Can't close the ssh connection %v", err)
				}
				return
			default:
				// Fire the done event to all goroutines.
				// Let other channel doesn't try to send the
				// back the client as the channel is closed.
				done <- struct{}{}
				clientCh <- client
			}
		}()

		// Create a time ticker
		tick := time.NewTicker(retryDelay)
		select {
		case <-tick.C:
			// if the delay is reached, it should start the other connection and try again.
			continue
		case <-ctx.Done():
			// if we reach the context deadline. We should break the loop
			return nil, ctx.Err()
		case cl := <-clientCh:
			// if we receive the client, it means the connection should be established success.
			return cl, nil
		}
	}

	// We wait for every go routines we created
	wg.Wait()

	// Do the final check. If we can't get the client back, or reach
	// the context deadline. It should reach the max retry.
	select {
	case cl := <-clientCh:
		return cl, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, ReachMaxRetry
	}
}

// GetConnectedDUTIPs get all active DUTs IP
//TODO we are waiting for the /leases/dnsmasq.leases to find all the connected DUTs
func GetConnectedDUTIPs() ([]string, error) {
	return []string{}, nil
}
