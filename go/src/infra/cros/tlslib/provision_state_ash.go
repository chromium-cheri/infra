// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tlslib

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

const (
	tempStagingDir        = "/tmp/_tls_chrome_deploy"
	targetDir             = "/opt/google/chrome"
	mountRootRWCmd        = "mount -o remount,rw /"
	autotestTestBinaryDir = "/usr/local/autotest/deps/chrome_test/test_src/out/Release/"
	tastTestBinaryDir     = "/usr/local/libexec/chrome-binary-tests/"
)

type provisionAshState struct {
	s          *Server
	c          *ssh.Client
	dutName    string
	bundlePath string
}

type copyPath struct {
	path string
	exe  bool
}

var copyPaths = [...]copyPath{
	copyPath{"ash_shell", false},
	copyPath{"aura_demo", false},
	copyPath{"chrome", true},
	copyPath{"chrome-wrapper", false},
	copyPath{"chrome.pak", false},
	copyPath{"chrome_100_percent.pak", false},
	copyPath{"chrome_200_percent.pak", false},
	copyPath{"content_shell", true},
	copyPath{"content_shell.pak", false},
	copyPath{"extensions/", false},
	copyPath{"lib/*.so", true},
	copyPath{"libffmpegsumo.so", true},
	copyPath{"libpdf.so", true},
	copyPath{"libppGoogleNaClPluginChrome.so", true},
	copyPath{"libosmesa.so", true},
	copyPath{"libwidevinecdmadapter.so", true},
	copyPath{"libwidevinecdm.so", true},
	copyPath{"locales/", false},
	copyPath{"nacl_helper_bootstrap", false},
	copyPath{"nacl_irt_*.nexe", true},
	copyPath{"nacl_helper", true},
	copyPath{"resources/", false},
	copyPath{"resources.pak", false},
	copyPath{"xdg-settings", false},
	copyPath{"*.png", false},
}

// test binaries
var testPaths = [...]copyPath{
	copyPath{"capture_unittests", true},
	copyPath{"dawn_end2end_tests", true},
	copyPath{"dawn_unittests", true},
	copyPath{"decode_test", true},
	copyPath{"jpeg_decode_accelerator_unittest", true},
	copyPath{"jpeg_encode_accelerator_unittest", true},
	copyPath{"ozone_gl_unittests", true},
	copyPath{"sandbox_linux_unittests", true},
	copyPath{"vaapi_unittest", true},
	copyPath{"video_decode_accelerator_perf_tests", true},
	copyPath{"video_decode_accelerator_tests", true},
	copyPath{"video_encode_accelerator_perf_tests", true},
	copyPath{"video_encode_accelerator_tests", true},
	copyPath{"wayland_client_perftests", true},
	copyPath{"video_decode_accelerator_unittest", true},
	copyPath{"video_encode_accelerator_unittest", true},
}

func newProvisionAshState(s *Server, req *tls.ProvisionAshRequest) (*provisionAshState, error) {
	p := &provisionAshState{
		s:       s,
		dutName: req.Name,
	}

	// Verify the incoming request path oneof is valid.
	switch t := req.GetBundle().GetPathOneof().(type) {
	case *tls.ProvisionAshRequest_AshBundle_GsBundlePath:
		p.bundlePath = req.GetBundle().GetGsBundlePath()
	default:
		return nil, fmt.Errorf("newProvisionState: unsupported ImagePathOneof in ProvisionDutRequest, %T", t)
	}
	return p, nil
}

func (p *provisionAshState) connect(ctx context.Context, addr string) (func(), error) {
	c, err := p.s.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: DUT unreachable, %s", err)
	}

	p.c = c
	disconnect := func() {
		p.s.clientPool.Put(addr, p.c)
	}
	return disconnect, nil
}

func (p *provisionAshState) prepareStagingDir(ctx context.Context) error {
	if !strings.HasSuffix(p.bundlePath, ".tar") {
		return fmt.Errorf("provisionAsh: only tar is supported now, %s", p.bundlePath)
	}

	delCmd := fmt.Sprintf("rm -rf %s", tempStagingDir)
	if err := runCmd(p.c, delCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to delete temp directory, %s", err)
	}

	mkdirCmd := fmt.Sprintf("mkdir -p %s", tempStagingDir)
	if err := runCmd(p.c, mkdirCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to create temp directory, %s", err)
	}

	url, err := p.s.cacheForDut(ctx, p.bundlePath, p.dutName)
	if err != nil {
		return fmt.Errorf("provisionAsh: failed to get GS Cache server, %s", err)
	}

	downloadCmd := fmt.Sprintf("curl %s | tar --ignore-command-error --overwrite --preserve-permissions --directory=%s -xf -", url, tempStagingDir)
	if err := runCmd(p.c, downloadCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed extract bundle, %s", err)
	}
	return nil
}

func (p *provisionAshState) ensureTargetDirs(ctx context.Context) error {
	mkdirCmd := fmt.Sprintf("mkdir -p %s", targetDir)
	if err := runCmd(p.c, mkdirCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to create target directory, %s", err)
	}

	mkdirCmd = fmt.Sprintf("mkdir -p %s", autotestTestBinaryDir)
	if err := runCmd(p.c, mkdirCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to create autotest directory, %s", err)
	}

	mkdirCmd = fmt.Sprintf("mkdir -p %s", tastTestBinaryDir)
	if err := runCmd(p.c, mkdirCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to create tast directory, %s", err)
	}

	return nil
}

func (p *provisionAshState) mountRootfsAsWritable(ctx context.Context) error {
	if err := runCmd(p.c, mountRootRWCmd); err != nil {
		return fmt.Errorf("provision Ash: failed to mount rootfs writable, %s", err)
	}
	return nil
}

func (p *provisionAshState) isChromeInUse(ctx context.Context) bool {
	cmd := fmt.Sprintf("lsof %s/chrome", targetDir)
	if err := runCmd(p.c, cmd); err != nil {
		return false
	}
	return true
}

func (p *provisionAshState) killAshChrome(ctx context.Context) error {
	log.Printf("provisionAsh: killing chrome...")
	if err := runCmd(p.c, "stop ui"); err != nil {
		// stop ui returns error when UI is terminated, so ignore error here
		log.Printf("provision Ash: failed to stop ui, %s", err)
	}

	for start := time.Now(); time.Since(start) < 10*time.Second; {
		if !p.isChromeInUse(ctx) {
			break
		}
		log.Printf("provision Ash: Chrome binary is still running, killing...")
		if err := runCmd(p.c, "pkill 'chrome|session_manager'"); err != nil {
			return fmt.Errorf("provisionAsh: failed run pkill, %s", err)
		}
		time.Sleep(2 * time.Second)
	}

	if p.isChromeInUse(ctx) {
		return fmt.Errorf("provisionAsh: failed to stop ui")
	}
	return nil
}

func (p *provisionAshState) deploy(ctx context.Context) error {
	log.Printf("provisionAsh: copying files...")
	for _, cp := range copyPaths {
		source := fmt.Sprintf("%s/%s", tempStagingDir, cp.path)
		target := filepath.Dir(fmt.Sprintf("%s/%s", targetDir, cp.path))

		if exists, err := pathExists(p.c, source); err != nil {
			return fmt.Errorf("provisionAsh: failed to run pathExists, %s", err)
		} else if !exists {
			continue
		}

		cmd := fmt.Sprintf("rsync -av %s %s", source, target)
		if err := runCmd(p.c, cmd); err != nil {
			return fmt.Errorf("provisionAsh: failed run rsync, %s", err)
		}

		if cp.exe {
			chmodCmd := fmt.Sprintf("chmod 755 %s", target)
			if err := runCmd(p.c, chmodCmd); err != nil {
				return fmt.Errorf("provisionAsh: failed run chmod, %s", err)
			}
		}
	}

	for _, cp := range testPaths {
		source := fmt.Sprintf("%s/%s", tempStagingDir, cp.path)
		autotestTarget := filepath.Dir(fmt.Sprintf("%s/%s", autotestTestBinaryDir, cp.path))
		tastTarget := filepath.Dir(fmt.Sprintf("%s/%s", tastTestBinaryDir, cp.path))

		if exists, err := pathExists(p.c, source); err != nil {
			return fmt.Errorf("provisionAsh: failed to run pathExists, %s", err)
		} else if !exists {
			continue
		}

		cmd := fmt.Sprintf("rsync -av %s %s", source, autotestTarget)
		if err := runCmd(p.c, cmd); err != nil {
			return fmt.Errorf("provisionAsh: failed run rsync, %s", err)
		}

		cmd = fmt.Sprintf("rsync -av %s %s", source, tastTarget)
		if err := runCmd(p.c, cmd); err != nil {
			return fmt.Errorf("provisionAsh: failed run rsync, %s", err)
		}

		if cp.exe {
			chmodCmd := fmt.Sprintf("chmod 755 %s %s", autotestTarget, tastTarget)
			if err := runCmd(p.c, chmodCmd); err != nil {
				return fmt.Errorf("provisionAsh: failed run chmod, %s", err)
			}
		}
	}
	return nil
}

func (p *provisionAshState) cleanUp(ctx context.Context) error {
	if err := runCmd(p.c, "killall -HUP dbus-daemon"); err != nil {
		return fmt.Errorf("provisionAsh: failed to reload dbus, %s", err)
	}
	if err := runCmd(p.c, "start ui"); err != nil {
		return fmt.Errorf("provisionAsh: failed to start ui, %s", err)
	}

	rmCmd := fmt.Sprintf("rm -rf %s", tempStagingDir)
	if err := runCmd(p.c, rmCmd); err != nil {
		return fmt.Errorf("provisionAsh: failed to remove staging dir, %s", err)
	}
	return nil
}

func (p *provisionAshState) provisionAsh(ctx context.Context) error {
	if err := p.prepareStagingDir(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to prepare staging directory, %s", err)
	}

	if err := p.ensureTargetDirs(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to ensure target directory, %s", err)
	}

	if err := p.mountRootfsAsWritable(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to mount rootfs, %s", err)
	}

	if err := p.killAshChrome(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to kill chrome, %s", err)
	}

	if err := p.deploy(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to deploy files, %s", err)
	}

	if err := p.cleanUp(ctx); err != nil {
		return fmt.Errorf("provisionAsh: failed to clean up, %s", err)
	}
	return nil
}
