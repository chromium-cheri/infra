// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) provision(req *tls.ProvisionDutRequest, opName string) {
	log.Printf("provision: started %v", opName)
	defer func() {
		log.Printf("provision: finished %v", opName)
	}()

	setError := func(opErr *status.Status) {
		if err := s.lroMgr.SetError(opName, opErr); err != nil {
			log.Printf("provision: failed to set Operation error, %s", err)
		}
	}

	// Set a timeout for provisioning.
	// TODO(kimjae): Tie the context with timeout to op.
	ctx, cancel := context.WithTimeout(context.TODO(), time.Hour)
	defer cancel()

	p, err := newProvisionState(s, req)
	if err != nil {
		setError(newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: failed to create provisionState, %s", err),
			tls.ProvisionDutResponse_REASON_INVALID_REQUEST))
		return
	}

	// Verify that the DUT is reachable.
	addr, err := s.getSSHAddr(ctx, req.GetName())
	if err != nil {
		setError(newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: DUT SSH address unattainable prior to provisioning, %s", err),
			tls.ProvisionDutResponse_REASON_INVALID_REQUEST))
		return
	}

	// Connect to the DUT.
	disconnect, err := p.connect(ctx, addr)
	if err != nil {
		setError(newOperationError(
			codes.FailedPrecondition,
			fmt.Sprintf("provision: DUT unreachable prior to provisioning (SSH client), %s", err),
			tls.ProvisionDutResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION))
		return
	}
	defer disconnect()

	// Provision the OS.
	select {
	case <-ctx.Done():
		setError(newOperationError(
			codes.DeadlineExceeded,
			"provision: timed out before provisioning OS",
			tls.ProvisionDutResponse_REASON_PROVISIONING_TIMEDOUT))
		return
	default:
	}
	// Get the current builder path.
	builderPath, err := getBuilderPath(p.c)
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provision: failed to get the builder path from DUT, %s", err),
			tls.ProvisionDutResponse_REASON_PROVISIONING_FAILED))
		return
	}
	// Only provision the OS if the DUT is not on the requested OS.
	if builderPath != p.targetBuilderPath {
		if err := p.provisionOS(ctx); err != nil {
			setError(newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to provision OS, %s", err),
				tls.ProvisionDutResponse_REASON_PROVISIONING_FAILED))
			return
		}

		// After a reboot, need a new client connection.
		sshCtx, cancel := context.WithTimeout(context.TODO(), 300*time.Second)
		defer cancel()

		disconnect, err := p.connect(sshCtx, addr)
		if err != nil {
			setError(newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to connect to DUT after reboot, %s", err),
				tls.ProvisionDutResponse_REASON_PROVISIONING_FAILED))
			return
		}
		defer disconnect()

		if err := p.verifyOSProvision(); err != nil {
			setError(newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to verify OS provision, %s", err),
				tls.ProvisionDutResponse_REASON_PROVISIONING_FAILED))
			return
		}
	} else {
		log.Printf("provision: Operation=%s skipped as DUT is already on builder path %s", opName, builderPath)
	}

	// Provision DLCs.
	select {
	case <-ctx.Done():
		setError(newOperationError(
			codes.DeadlineExceeded,
			"provision: timed out before provisioning DLCs",
			tls.ProvisionDutResponse_REASON_PROVISIONING_TIMEDOUT))
		return
	default:
	}
	if err := p.provisionDLCs(ctx, req.GetDlcSpecs()); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provision: failed to provision DLCs, %s", err),
			tls.ProvisionDutResponse_REASON_PROVISIONING_FAILED))
		return
	}

	if err := s.lroMgr.SetResult(opName, &tls.ProvisionDutResponse{}); err != nil {
		log.Printf("provision: failed to set Opertion result, %s", err)
	}
}
