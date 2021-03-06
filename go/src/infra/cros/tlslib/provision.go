// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path"
	"regexp"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) provision(req *tls.ProvisionDutRequest, opName string) {
	log.Printf("provision: started %v", opName)

	// Set a timeout for provisioning.
	// TODO(kimjae): Tie the context with timeout to op by passing to lroMgr.
	ctx, cancel := context.WithTimeout(s.ctx, time.Hour)
	defer cancel()

	defer func() {
		provisionDutCounter.Add(ctx, 1)
		log.Printf("provision: finished %v", opName)
	}()

	setError := func(opErr *status.Status) {
		if err := s.lroMgr.SetError(opName, opErr); err != nil {
			log.Printf("provision: failed to set Operation error, %s", err)
		}
	}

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

const (
	componentsPath            = "/var/lib/imageloader"
	hashtreeFileName          = "hashtree"
	lacrosComponentName       = "lacros"
	lacrosGsImage             = "lacros_compressed.squash"
	lacrosGsImageVersion      = "VERSION"
	lacrosGsReleasePathPrefix = "gs://chromeos-unsigned/desktop-5c0tCh"
	lacrosGsBuilderPathPrefix = "gs://chrome-test-builds/lacros"
	lacrosImage               = "image.squash"
	lastestVersionFileName    = "latest-version"
	manifestFileName          = "imageloader.json"
	tableFileName             = "table"
)

var reLacrosVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`)

func (s *Server) provisionLacros(req *tls.ProvisionLacrosRequest, opName string) {
	log.Printf("provisionLacros: started %v", opName)

	// Set a timeout for provisioning Lacros.
	// TODO(kimjae): Tie the context with timeout to op by passing to lroMgr.
	ctx, cancel := context.WithTimeout(s.ctx, time.Hour)
	defer cancel()

	defer func() {
		log.Printf("provisionLacros: finished %v", opName)
	}()

	setError := func(opErr *status.Status) {
		if err := s.lroMgr.SetError(opName, opErr); err != nil {
			log.Printf("provision: failed to set Operation error, %s", err)
		}
	}

	// Verify the incoming request path oneof is valid.
	lacrosGsPathPrefix := ""
	switch t := req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix should be in the format:
	// gs://chrome-unsigned/desktop-5c0tCh/RELEASE_VERSION/lacros/PLATFORM_NAME
	case *tls.ProvisionLacrosRequest_LacrosImage_GsPathPrefix:
		lacrosGsPathPrefix = req.GetImage().GetGsPathPrefix()
	default:
		setError(newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provisionLacros: unsupported ImagePathOneof in ProvisionLacrosRequest, %T", t),
			tls.ProvisionLacrosResponse_REASON_INVALID_REQUEST))
		return
	}

	// Verify that the DUT is reachable.
	dutName := req.GetName()
	addr, err := s.getSSHAddr(ctx, dutName)
	if err != nil {
		setError(newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provisionLacros: DUT SSH address unattainable prior to provisioning Lacros, %s", err),
			tls.ProvisionLacrosResponse_REASON_INVALID_REQUEST))
		return
	}

	// Create a connection to the DUT.
	c, err := s.clientPool.GetContext(ctx, addr)
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: DUT unreachable prior to provisioning Lacros (SSH client), %s", err),
			tls.ProvisionLacrosResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION))
		return
	}
	defer s.clientPool.Put(addr, c)

	// Extract the Lacros version number from the VERSION file.
	lacrosGsVersionPath := path.Join(lacrosGsPathPrefix, lacrosGsImageVersion)
	versionURL, err := s.cacheForDut(ctx, lacrosGsVersionPath, dutName)
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to CacheForDut Lacros version, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosVersion, err := runCmdOutput(c, fmt.Sprintf("curl -s %s", versionURL))
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to get Lacros squashfs blocks count, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosVersion = strings.TrimSpace(lacrosVersion)
	if !reLacrosVersion.Match([]byte(lacrosVersion)) {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: bad Lacros version (%s), %s", lacrosVersion, err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	log.Printf("LALA: %s", lacrosVersion)

	// Download Lacros as a component.
	lacrosGsImagePath := path.Join(lacrosGsPathPrefix, lacrosGsImage)
	url, err := s.cacheForDut(ctx, lacrosGsImagePath, dutName)
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to CacheForDut, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosRootComponentPath := path.Join(componentsPath, lacrosComponentName)
	lacrosComponentPath := path.Join(lacrosRootComponentPath, lacrosVersion)
	lacrosImagePath := path.Join(lacrosComponentPath, lacrosImage)
	if err := runCmd(c, fmt.Sprintf("mkdir -p %s && curl %s --output %s", lacrosComponentPath, url, lacrosImagePath)); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to install Lacros image from %s, %s", lacrosGsImagePath, err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}

	// Get the Lacros image block count.
	lacrosBlocks, err := runCmdOutput(c,
		"echo \"($(stat -c%s "+lacrosImagePath+") + 4096 - 1) / 4096\" | bc")
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to get Lacros squashfs blocks count, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosBlocks = strings.TrimSpace(lacrosBlocks)

	// Generate the verity (hashtree and table) from Lacros squashfs.
	lacrosHashtreePath := path.Join(lacrosComponentPath, hashtreeFileName)
	lacrosTablePath := path.Join(lacrosComponentPath, tableFileName)
	if err := runCmd(c,
		fmt.Sprintf("verity mode=create alg=sha256 payload=%s payload_blocks=%s hashtree=%s salt=random > %s",
			lacrosImagePath, lacrosBlocks, lacrosHashtreePath, lacrosTablePath)); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to generate verity for Lacros image, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}

	// Write the Lacros version to the latest-version file.
	lacrosLastestVersionPath := path.Join(lacrosRootComponentPath, lastestVersionFileName)
	if err := runCmd(c, fmt.Sprintf("echo -n %s > %s", lacrosVersion, lacrosLastestVersionPath)); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to write Lacros version to latest-version file, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}

	// Append the hashtree (merkle tree) onto the end of the Lacros squashfs.
	if err := runCmd(c, fmt.Sprintf("cat %s >> %s", lacrosHashtreePath, lacrosImagePath)); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to append hashtree to Lacros image, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}

	// Get the Lacros image hash. (Must be after appending the hashtree)
	lacrosImageHash, err := runCmdOutput(c, fmt.Sprintf("sha256sum %s | cut -d' ' -f1", lacrosImagePath))
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to get Lacros image hash, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosImageHash = strings.TrimSpace(lacrosImageHash)

	// Get the Lacros table hash.
	lacrosTableHash, err := runCmdOutput(c, fmt.Sprintf("sha256sum %s | cut -d' ' -f1", lacrosTablePath))
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to get Lacros table hash, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosTableHash = strings.TrimSpace(lacrosTableHash)

	// Create the Lacros manifest file.
	lacrosManifestJSON, err := json.MarshalIndent(struct {
		ManifestVersion int    `json:"manifest-version"`
		FsType          string `json:"fs-type"`
		Version         string `json:"version"`
		ImageSha256Hash string `json:"image-sha256-hash"`
		TableSha256Hash string `json:"table-sha256-hash"`
	}{
		ManifestVersion: 1,
		FsType:          "squashfs",
		Version:         lacrosVersion,
		ImageSha256Hash: lacrosImageHash,
		TableSha256Hash: lacrosTableHash,
	}, "", "  ")
	if err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to Marshal Lacros manifest json, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}
	lacrosManifestPath := path.Join(lacrosComponentPath, manifestFileName)
	if err := runCmd(c, fmt.Sprintf("echo '%s' > %s", lacrosManifestJSON, lacrosManifestPath)); err != nil {
		setError(newOperationError(
			codes.Aborted,
			fmt.Sprintf("provisionLacros: failed to write Lacros manifest json to DUT, %s", err),
			tls.ProvisionLacrosResponse_REASON_PROVISIONING_FAILED))
		return
	}

	// Lacros provisioning was successful!
	if err := s.lroMgr.SetResult(opName, &tls.ProvisionLacrosResponse{}); err != nil {
		log.Printf("provisionLacros: failed to set Opertion result for %v, %s", opName, err)
	}
}

// runCmd interprets the given string command in a shell and returns the error if any.
func runCmd(c *ssh.Client, cmd string) error {
	s, err := c.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	b, err := s.CombinedOutput(cmd)
	if err != nil {
		err = fmt.Errorf("runCmd: %v, output: %q", err, b)
	}
	return err
}

// runCmdOutput interprets the given string command in a shell and returns stdout.
func runCmdOutput(c *ssh.Client, cmd string) (string, error) {
	s, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := s.Output(cmd)
	return string(b), err
}

// newOperationError is a helper in creating Operation_Error and marshals ErrorInfo.
func newOperationError(c codes.Code, msg string, reason interface{}) *status.Status {
	reasonStr := ""
	switch v := reason.(type) {
	case tls.ProvisionDutResponse_Reason:
		reasonStr = v.String()
	case tls.ProvisionLacrosResponse_Reason:
		reasonStr = v.String()
	default:
		panic("Failed to get reason type")
	}
	s := status.New(c, msg)
	s, err := s.WithDetails(&errdetails.ErrorInfo{
		Reason: reasonStr,
	})
	if err != nil {
		panic("Failed to set status details")
	}
	return s
}

func pathExists(c *ssh.Client, path string) (bool, error) {
	exists, err := runCmdOutput(c, fmt.Sprintf("[ -e %s ] && echo -n 1 || echo -n 0", path))
	if err != nil {
		return false, fmt.Errorf("path exists: failed to check if %s exists, %s", path, err)
	}
	return exists == "1", nil
}

// stopSystemDaemon stops system daemons than can interfere with provisioning.
func stopSystemDaemons(c *ssh.Client) {
	if err := runCmd(c, "stop ui"); err != nil {
		log.Printf("Stop system daemon: failed to stop UI daemon, %s", err)
	}
	if err := runCmd(c, "stop update-engine"); err != nil {
		log.Printf("Stop system daemon: failed to stop update-engine daemon, %s", err)
	}
}

func clearTPM(c *ssh.Client) error {
	return runCmd(c, "crossystem clear_tpm_owner_request=1")
}

func rebootDUT(c *ssh.Client) error {
	// Reboot in the background, giving time for the ssh invocation to cleanly terminate.
	return runCmd(c, "(sleep 2 && reboot) &")
}

func runLabMachineAutoReboot(c *ssh.Client) {
	const (
		labMachineFile = statefulPath + "/.labmachine"
	)
	err := runCmd(c, fmt.Sprintf("FILE=%s ; [ -f $FILE ] || ( touch $FILE ; start autoreboot )", labMachineFile))
	if err != nil {
		log.Printf("run lab machine autoreboot: failed to run autoreboot, %s", err)
	}
}

var reBuilderPath = regexp.MustCompile(`CHROMEOS_RELEASE_BUILDER_PATH=(.*)`)

func getBuilderPath(c *ssh.Client) (string, error) {
	// Read the /etc/lsb-release file.
	lsbRelease, err := runCmdOutput(c, "cat /etc/lsb-release")
	if err != nil {
		return "", fmt.Errorf("get builder path: %s", err)
	}

	// Find the os version within the /etc/lsb-release file.
	match := reBuilderPath.FindStringSubmatch(lsbRelease)
	if match == nil {
		return "", errors.New("get builder path: no builder path found in lsb-release")
	}
	return match[1], nil
}
