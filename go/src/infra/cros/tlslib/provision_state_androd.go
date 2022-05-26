// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

// TODO: (jonfan) filename with "_androd" is a deliberate typo.
// If the file is named "provision_state_android.go", it results in the following error:
//   No packages found for open file /usr/local/google/home/jonfan/git/chrome_infra/infra/go/src/infra/cros/tlslib/provision_state_android.go: <nil>.
//   If this file contains build tags, try adding "-tags=<build tag>" to your gopls "buildFlags" configuration (see (https://github.com/golang/tools/blob/master/gopls/doc/settings.md#buildflags-string).
//   Otherwise, see the troubleshooting guidelines for help investigating (https://github.com/golang/tools/blob/master/gopls/doc/troubleshooting.md).go list

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

type provisionAndroidState struct {
	s                 *Server
	c                 *ssh.Client
	labStationName    string
	imagePath         string
	targetBuilderPath string
	phoneSerialNo     string
	gmsCorePath       string
	gmsCoreChannel    string
	gmsCoreVersion    string
}

func newProvisionAndroidState(s *Server, req *tls.ProvisionAndroidRequest) (*provisionAndroidState, error) {
	// TODO: (jonfan) what flags to expose to flash android and gmscore?
	// TODO: (jonfan) Validate input
	p := &provisionAndroidState{
		s:              s,
		labStationName: req.Name,
		phoneSerialNo:  req.PhoneSerialNo,
	}

	switch t := req.GetGmsCore().GetPathOneof().(type) {
	case *tls.ProvisionAndroidRequest_GMSCoreBundle_Path:
		p.gmsCorePath = req.GetGmsCore().GetPath()
	case *tls.ProvisionAndroidRequest_GMSCoreBundle_Channel:
		p.gmsCoreChannel = req.GetGmsCore().GetChannel()
	case *tls.ProvisionAndroidRequest_GMSCoreBundle_Version:
		p.gmsCoreVersion = req.GetGmsCore().GetVersion()
	default:
		return nil, fmt.Errorf("newProvisionAndroidState: unsupported GmsCorePathOneof in ProvisionAndroidRequest, %T", t)
	}
	return p, nil
}

// connect connects to labstation
// Return value contains a disconnect() function which can be called as a deferred call.
func (p *provisionAndroidState) connect(ctx context.Context, addr string) (func(), error) {
	c, err := p.s.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: LabStation unreachable, %w", err)
	}
	p.c = c

	// TODO (jonfan): move to (p *provisionAndroidState) disconnect which offers more flexibility on clean up.
	disconnect := func(c *ssh.Client) func() {
		return func() {
			p.s.clientPool.Put(addr, c)
		}
	}(p.c)
	return disconnect, nil
}

// provisionAndroid will provisionAndroid the OS, but on failure it will set op.Result to longrunning.Operation_Error
// and return the same error message
func (p *provisionAndroidState) provisionAndroid(ctx context.Context) error {
	log.Println("provisionAndroid: start")

	// TODO: (jonfan) Does tls provisioning offer android OS provisioning?
	// Check with Sergey to see if this is a requirement and whether the Paris
	// Android OS provisioning code can support this usecase also.

	if err := p.provisionGMSCore(ctx); err != nil {
		return fmt.Errorf("provisionAndroid: failed to provision gmsCore: %w", err)
	}
	// TODO: (jonfan) Do we need to provide Pre/Post installation hook for misc tasks like Snippet provisioning?
	return nil
}

func (p *provisionAndroidState) provisionGMSCore(ctx context.Context) error {
	log.Println("provisionGMSCore: start")
	if err := p.ensureADB(ctx, 5*time.Second); err != nil {
		return err
	}

	path, err := p.lookupGMSCorePath(ctx)
	if err != nil {
		return fmt.Errorf("provisionGMSCore: failed to find the GMSCorePath: %w", err)
	}

	// Copy apk to labstation
	remoteFile, err := p.copyFileToServer(ctx, path, "")
	if err != nil {
		return fmt.Errorf("provisionGMSCore: failed to copy file from %s to server: %w", path, err)
	}

	return p.installApk(ctx, remoteFile)
}

func (p *provisionAndroidState) ensureADB(ctx context.Context, timeOut time.Duration) error {
	// Provide a polling construct with timeout to ensure that abd is up and running.
	ctx, cancel := context.WithTimeout(context.Background(), timeOut)
	defer cancel()

	for {
		// Ensure adb has access to the phone with serial no
		listDeviceCmd := fmt.Sprintf("adb devices -l | grep %s", p.phoneSerialNo)
		out, err := runCmdOutput(p.c, listDeviceCmd)
		if err == nil && strings.Trim(out, " \n") != "" {
			log.Printf("ensureADB: abd is successful. stdout: %s", out)
			return nil
		}

		// Timeout
		if ctx.Err() != nil {
			return fmt.Errorf("ensureADB: timeout waiting for adb after %d seconds", (time.Duration(timeOut) * time.Second))
		}

		log.Println("ensureADB: adb not available. sleep")
		time.Sleep(2 * time.Second)
	}
}

func (p *provisionAndroidState) getApkLocation(ctx context.Context, minVersion string) (string, error) {
	sdkVersion, err := getSDKVersion(ctx, p.c, p.phoneSerialNo)
	if err != nil {
		return "", fmt.Errorf("getApkLocation: failed to get sdkVersion: %s", err)
	}

	buildType, err := getGmsCoreBuildType(ctx, sdkVersion)
	if err != nil {
		return "", fmt.Errorf("getApkLocation: failed to get GmsCore BuildType: %s", err)
	}

	arch, err := getGmsCoreArchitecture(ctx, p.c, p.phoneSerialNo)
	if err != nil {
		return "", fmt.Errorf("getApkLocation: failed to get GmsCore Architecture: %s", err)
	}

	apkPath, err := getApk(ctx, minVersion, buildType, arch, DENSITY_ALLDPI)
	if err != nil {
		return "", fmt.Errorf("getApkLocation: failed to GmsCore apk path: %w", err)
	}

	// x20 contents are available in read only mode under /google/data/ro
	if strings.HasPrefix(apkPath, "/x20") {
		apkPath = strings.Replace(apkPath, "/x20", "/google/data/ro", 1)
	}

	return apkPath, nil
}

func (p *provisionAndroidState) lookupGMSCorePath(ctx context.Context) (string, error) {
	if p.gmsCorePath != "" {
		return p.gmsCorePath, nil
	}
	if p.gmsCoreVersion != "" {
		// With a gmscore version together with devices information
		// like sdkVersion, DPI, buildType and architecture, we can lookup the apk path
		apkLocation, err := p.getApkLocation(ctx, p.gmsCoreVersion)
		if err != nil {
			return "", err
		}
		return apkLocation, nil
	}
	if p.gmsCoreChannel != "" {
		// With a gmscore channel, we can lookup the range of versions for the latest
		// builds under this chanell.
		// Then together with devices information
		// like sdkVersion, DPI, buildType and architecture, we can lookup the apk path
		minVersion, err := getChannelVersion(ctx, p.gmsCoreChannel)
		if err != nil || minVersion == "" {
			return "", fmt.Errorf("lookupGMSCorePath: cannot get minVersion: %s", err)
		}
		apkLocation, err := p.getApkLocation(ctx, minVersion)
		if err != nil {
			return "", err
		}
		return apkLocation, nil
	}
	return "", fmt.Errorf("lookupGMSCorePath: No information is provided to locate GMSCore. Please specify version, path or channel.")
}

func (p *provisionAndroidState) installApk(ctx context.Context, path string) error {
	log.Printf("installApk: start %s", path)

	// Install Apk, cleanup and reboot adb
	installCmd := fmt.Sprintf("adb install -r -d %s && rm %s && adb reboot", path, path)
	if err := runCmd(p.c, installCmd); err != nil {
		return fmt.Errorf("installApk: failed to install apk from %s: %v", path, err)
	}

	// `adb reboot` returns right away and sometimes it takes 30 seconds for adb to be usable.
	// Enable adb is running before returning
	if err := p.ensureADB(ctx, 60*time.Second); err != nil {
		return fmt.Errorf("installApk: adb is available after rebooting")
	}

	return nil
}

// copyFileToServer copies a file from local to a remote server under remotePath
// If remotePath is not given, this will create a temp directory to hold the file.
// The function returns the final location of the uploaded file.
func (p *provisionAndroidState) copyFileToServer(ctx context.Context, localPath string, remotePath string) (string, error) {
	// TODO: (jonfan) Check if there is SCP golang package. Also this helper function should reside in other files.
	// TODO: (jonfan) Caching of GCS/x20 files

	// Copy apk to labstation
	fileName := filepath.Base(localPath)

	if remotePath == "" {
		// if remotePath is not provided, a temporary directory will be created
		cmdOut, err := runCmdOutput(p.c, "mktemp -d /tmp/gmscore_XXXXXX")
		if err != nil {
			return "", fmt.Errorf("copyFileToServer: cannot create temp directory %v", err)
		}
		remotePath = strings.Trim(cmdOut, " \n")
	}

	remoteFile := remotePath + "/" + fileName

	//Extract port number from hostname
	strArray := strings.Split(p.labStationName, ":")
	port := ""

	if len(strArray) > 0 {
		port = fmt.Sprintf("-P %s", strArray[1])
	}

	// TODO: (jonfan) Figure out password less scp
	cmd := fmt.Sprintf(`sshpass -p test0000 scp -o "StrictHostKeyChecking no" %s %s  root@%s:%s/`, port, localPath, strArray[0], remotePath)

	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("copyFileToServer: cannot copy file to server with cmd: %s stdout: %s  err: %v", cmd, out, err)
	}
	return remoteFile, nil
}
