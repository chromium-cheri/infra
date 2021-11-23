// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net/url"
	"os"
	"path"
	"strings"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

type provisionState struct {
	s                 *Server
	c                 *ssh.Client
	dutName           string
	imagePath         string
	targetLsbHash     string
	sourceLsbHash     string
	forceProvisionOs  bool
	targetBuilderPath string
	preventReboot     bool
	rootfsTempFile    *os.File
}

const (
	fetchUngzipConvertCmd = `curl -S -s -v -# -C - --retry 3 --retry-delay 60 %[1]s | gzip -d | dd of=%[2]s obs=2M
pipestatus=("${PIPESTATUS[@]}")
if [[ "${pipestatus[0]}" -ne 0 ]]; then
  echo "$(date --rfc-3339=seconds) ERROR: Fetching %[1]s failed." >&2
  exit 1
elif [[ "${pipestatus[1]}" -ne 0 ]]; then
  echo "$(date --rfc-3339=seconds) ERROR: Decompressing %[1]s failed." >&2
  exit 1
elif [[ "${pipestatus[2]}" -ne 0 ]]; then
  echo "$(date --rfc-3339=seconds) ERROR: Writing to %[2]s failed." >&2
  exit 1
fi`
	ddPartitionCmd = `dd if=%[1]s of=%[2]s obs=2M || echo "$(date --rfc-3339=seconds) ERROR: Writing from %[1]s to %[2]s failed." >&2`
)

func newProvisionState(s *Server, req *tls.ProvisionDutRequest) (*provisionState, error) {
	p := &provisionState{
		s:                s,
		dutName:          req.Name,
		forceProvisionOs: req.ForceProvisionOs,
		preventReboot:    req.PreventReboot,
	}

	// Verify the incoming request path oneof is valid.
	switch t := req.GetTargetBuild().GetPathOneof().(type) {
	// Requests with gs_path_prefix should be in the format:
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ChromeOsImage_GsPathPrefix:
		p.imagePath = req.GetTargetBuild().GetGsPathPrefix()
	default:
		return nil, fmt.Errorf("newProvisionState: unsupported ImagePathOneof in ProvisionDutRequest, %T", t)
	}

	u, uErr := url.Parse(p.imagePath)
	if uErr != nil {
		return nil, fmt.Errorf("setPaths: failed to parse path %s, %s", p.imagePath, uErr)
	}

	d, version := path.Split(u.Path)
	p.targetBuilderPath = path.Join(path.Base(d), version)

	return p, nil
}

func (p *provisionState) connect(ctx context.Context, addr string) (func(), error) {
	c, err := p.s.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: DUT unreachable, %s", err)
	}

	p.c = c
	disconnect := func(c *ssh.Client) func() {
		return func() {
			p.s.clientPool.Put(addr, c)
		}
	}(p.c)
	return disconnect, nil
}

// shouldProvisionOS determines if we should provision and downloads a temp copy of rootfs.
// Callers should ensure they clean up the temporary file containing the rootfs bin that was created.
func (p *provisionState) shouldProvisionOS(ctx context.Context) (*os.File, error) {
	// Get the current lsb hash on the dut, then download the rootfs and examine if it matches.
	// If it matches then we should skip provisioning. If the currently provisioned lsb hash is
	// missing or fails to be retrieved, force provisioning.
	existingLsbHash, err := getDutLsbHash(p.c)
	if err != nil {
		log.Printf("provision: failed to get pre-provision /etc/lsb-release hash, %s", err)
		return nil, err
	}
	// Only provision the OS if any of the following are true:
	//  - the DUT is not on the requested OS.
	//  - the force marker exists on the DUT.
	//  - the force flag was used to provision.
	url, err := p.s.cacheForDut(ctx, path.Join(p.imagePath, "full_dev_part_ROOT.bin.gz"), p.dutName)
	if err != nil {
		return nil, fmt.Errorf("install root: failed to get GS Cache URL, %s", err)
	}

	// Download the rootfs to a tempfile, mount and cat the lsb-release.
	rootfsBin, err := ioutil.TempFile("", "rootfs")
	if err != nil {
		return nil, fmt.Errorf("creation of rootfs temp file failed, %s", err)
	}

	err = runCmd(p.c, fmt.Sprintf(fetchUngzipConvertCmd, url, rootfsBin.Name()))
	if err != nil {
		return nil, fmt.Errorf("creation of rootfs temp file failed, %s", err)
	}

	// Mount, get hash, unmount.
	err = runCmd(p.c, fmt.Sprintf("tmpmnt=$(mktemp -d) && mount -o ro %s ${tmpmnt}", rootfsBin.Name()))
	if err != nil {
		return nil, fmt.Errorf("mounting rootfs to temp mount failed, %s", err)
	}

	targetLsbHash, err := runCmdOutput(p.c, "md5sum ${tmpmnt}/etc/lsb-release")
	if err != nil {
		return nil, fmt.Errorf("getting md5 hash of /etc/lsb-release within tmp rootfs mount failed, %s", err)
	}

	p.targetLsbHash = targetLsbHash

	err = runCmd(p.c, "{ umount ${tmpmnt} || true; } && { rmdir ${tmpmnt} || true; }")
	if err != nil {
		return nil, fmt.Errorf("unmount and removal of temporary mount point failed, %s", err)
	}

	if existingLsbHash != p.targetLsbHash {
		log.Printf("DUT /etc/lsb-release mismatch, continuing to provision DUT from %s to %s", existingLsbHash, p.targetLsbHash)
		return rootfsBin, nil
	}
	if shouldForceProvision(p.c) || p.forceProvisionOs {
		log.Printf("Going to force provision")
		return rootfsBin, nil
	}
	return rootfsBin, nil
}

// provisionOS will provision the OS and return the hash of the /etc/lsb-release file provisioned,
// but on failure it will set op.Result to longrunning.Operation_Error and return the same error message
func (p *provisionState) provisionOS(ctx context.Context) error {
	r, err := getRootDev(p.c)
	if err != nil {
		return fmt.Errorf("provisionOS: failed to get root device from DUT, %s", err)
	}

	stopSystemDaemons(p.c)

	// Only clear the inactive verified DLC marks if the DLCs exist.
	dlcsExist, err := pathExists(p.c, dlcLibDir)
	if err != nil {
		return fmt.Errorf("provisionOS: failed to check if DLC is enabled, %s", err)
	}
	if dlcsExist {
		if err := clearInactiveDLCVerifiedMarks(p.c, r); err != nil {
			return fmt.Errorf("provisionOS: failed to clear inactive verified DLC marks, %s", err)
		}
	}

	pi := getPartitionInfo(r)
	if err := p.installPartitions(ctx, pi); err != nil {
		return fmt.Errorf("provisionOS: failed to provision the OS, %s", err)
	}
	err = p.postInstall(pi)
	if err != nil {
		p.revertPostInstall(pi)
		return fmt.Errorf("provisionOS: failed to set next kernel, %s", err)
	}
	if err := clearTPM(p.c); err != nil {
		p.revertPostInstall(pi)
		return fmt.Errorf("provisionOS: failed to clear TPM owner, %s", err)
	}
	if p.preventReboot {
		log.Printf("provisionOS: reboot prevented by request")
	} else if err := rebootDUT(ctx, p.c); err != nil {
		return fmt.Errorf("provisionOS: failed to reboot DUT, %s", err)
	}
	return nil
}

func (p *provisionState) wipeStateful(ctx context.Context) error {
	if p.preventReboot {
		log.Printf("wipeStateful: wipe skipped as reboot will be prevented by request")
		return nil
	}

	if err := runCmd(p.c, "echo 'fast keepimg' > /mnt/stateful_partition/factory_install_reset"); err != nil {
		return fmt.Errorf("wipeStateful: Failed to to write to factory reset file, %s", err)
	}

	runLabMachineAutoReboot(p.c)
	if err := rebootDUT(ctx, p.c); err != nil {
		return fmt.Errorf("wipeStateful: failed to reboot DUT, %s", err)
	}
	return nil
}

func (p *provisionState) provisionStateful(ctx context.Context) error {
	stopSystemDaemons(p.c)

	if err := p.installStateful(ctx); err != nil {
		p.revertStatefulInstall()
		return fmt.Errorf("provisionStateful: failed to install stateful partition, %s", err)
	}
	if p.preventReboot {
		log.Printf("provisionStateful: reboot prevented by request")
	} else {
		runLabMachineAutoReboot(p.c)
		if err := rebootDUT(ctx, p.c); err != nil {
			return fmt.Errorf("provisionStateful: failed to reboot DUT, %s", err)
		}
	}
	return nil
}

func (p *provisionState) verifyOSProvision(imageLsbHash string) error {
	actualLsbHash, err := runCmdOutput(p.c, "md5sum /etc/lsb-release")
	if err != nil {
		return fmt.Errorf("verify OS provision: failed to get /etc/lsb-release hash, %s", err)
	}
	if actualLsbHash != imageLsbHash {
		return fmt.Errorf("/etc/lsb-release hashes differ, %s is on DUT, %s is in the image.", actualLsbHash, imageLsbHash)
	}
	return nil
}

// installKernel updates kernelPartition on disk.
func (p *provisionState) installKernel(ctx context.Context, pi partitionInfo) error {
	url, err := p.s.cacheForDut(ctx, path.Join(p.imagePath, "full_dev_part_KERN.bin.gz"), p.dutName)
	if err != nil {
		return fmt.Errorf("install kernel: failed to get GS Cache URL, %s", err)
	}
	return runCmd(p.c, fmt.Sprintf(fetchUngzipConvertCmd, url, pi.inactiveKernel))
}

// installRoot updates rootPartition on disk.
func (p *provisionState) installRoot(ctx context.Context, pi partitionInfo) error {
	return runCmd(p.c, fmt.Sprintf(ddPartitionCmd, p.rootfsTempFile.Name(), pi.inactiveRoot))
}

const (
	statefulPath           = "/mnt/stateful_partition"
	updateStatefulFilePath = statefulPath + "/.update_available"
)

// installStateful updates the stateful partition on disk (finalized after a reboot).
func (p *provisionState) installStateful(ctx context.Context) error {
	url, err := p.s.cacheForDut(ctx, path.Join(p.imagePath, "stateful.tgz"), p.dutName)
	if err != nil {
		return fmt.Errorf("install stateful: failed to get GS Cache URL, %s", err)
	}
	return runCmd(p.c, strings.Join([]string{
		fmt.Sprintf("rm -rf %[1]s %[2]s/var_new %[2]s/dev_image_new", updateStatefulFilePath, statefulPath),
		fmt.Sprintf("curl -v -# -C - --retry 3 --retry-delay 60 %s | tar --ignore-command-error --overwrite --directory=%s -xzf -", url, statefulPath),
		fmt.Sprintf("echo -n clobber > %s", updateStatefulFilePath),
	}, " && "))
}

func (p *provisionState) installPartitions(ctx context.Context, pi partitionInfo) error {
	if err := p.installKernel(ctx, pi); err != nil {
		log.Printf("installPartitions: failed to install kernel.")
		return err
	}
	if err := p.installRoot(ctx, pi); err != nil {
		log.Printf("installPartitions: failed to install rootfs.")
		return err
	}
	return nil
}

func (p *provisionState) postInstall(pi partitionInfo) error {
	return runCmd(p.c, strings.Join([]string{
		"tmpmnt=$(mktemp -d)",
		fmt.Sprintf("mount -o ro %s ${tmpmnt}", pi.inactiveRoot),
		fmt.Sprintf("${tmpmnt}/postinst %s", pi.inactiveRoot),
		"{ umount ${tmpmnt} || true; }",
		"{ rmdir ${tmpmnt} || true; }",
	}, " && "))
}

func (p *provisionState) revertStatefulInstall() {
	const (
		varNew      = "var_new"
		devImageNew = "dev_image_new"
	)
	varNewPath := path.Join(statefulPath, varNew)
	devImageNewPath := path.Join(statefulPath, devImageNew)
	err := runCmd(p.c, fmt.Sprintf("rm -rf %s %s %s", varNewPath, devImageNewPath, updateStatefulFilePath))
	if err != nil {
		log.Printf("revert stateful install: failed to revert stateful installation, %s", err)
	}
}

func (p *provisionState) revertPostInstall(pi partitionInfo) {
	if err := runCmd(p.c, fmt.Sprintf("/postinst %s 2>&1", pi.activeRoot)); err != nil {
		log.Printf("revert post install: failed to revert postinst, %s", err)
	}
}

func (p *provisionState) provisionDLCs(ctx context.Context, specs []*tls.ProvisionDutRequest_DLCSpec) error {
	if len(specs) == 0 {
		return nil
	}

	// Stop dlcservice daemon in order to not interfere with provisioning DLCs.
	if err := runCmd(p.c, "stop dlcservice"); err != nil {
		log.Printf("provision DLCs: failed to stop dlcservice daemon, %s", err)
	}
	defer func() {
		if err := runCmd(p.c, "start dlcservice"); err != nil {
			log.Printf("provision DLCs: failed to start dlcservice daemon, %s", err)
		}
	}()

	var err error
	r, err := getRootDev(p.c)
	if err != nil {
		return fmt.Errorf("provision DLCs: failed to get root device from DUT, %s", err)
	}

	// TODO(kimjae): Can parallelize, once outputs can be sorted.
	for _, spec := range specs {
		dlcID := spec.GetId()
		dlcOutputDir := path.Join(dlcCacheDir, dlcID, dlcPackage)
		if err := p.installDLC(ctx, spec, dlcOutputDir, getActiveDLCSlot(r)); err != nil {
			return fmt.Errorf("provision DLCs: failed to install the following DLC %s (%s)", dlcID, err)
		}
	}

	return nil
}

func (p *provisionState) installDLC(ctx context.Context, spec *tls.ProvisionDutRequest_DLCSpec, dlcOutputDir string, slot dlcSlot) error {
	verified, err := isDLCVerified(p.c, spec, slot)
	if err != nil {
		return fmt.Errorf("install DLC: failed is DLC verified check, %s", err)
	}

	dlcID := spec.GetId()
	// Skip installing the DLC if already verified.
	if verified {
		log.Printf("Provision DLC %s skipped as already verified", dlcID)
		return nil
	}

	dlcURL := path.Join(p.imagePath, "dlc", dlcID, dlcPackage, dlcImage)
	url, err := p.s.cacheForDut(ctx, dlcURL, p.dutName)
	if err != nil {
		return fmt.Errorf("install DLC: failed to get GS Cache server, %s", err)
	}

	dlcOutputSlotDir := path.Join(dlcOutputDir, string(slot))
	dlcOutputImage := path.Join(dlcOutputSlotDir, dlcImage)
	dlcCmd := fmt.Sprintf(`mkdir -p %[1]s && curl -v -# -C - --retry 3 --retry-delay 60 --output %[2]s %[3]s`,
		dlcOutputSlotDir, dlcOutputImage, url)
	if err := runCmd(p.c, dlcCmd); err != nil {
		return fmt.Errorf("provision DLC: failed to provision DLC %s, %s", dlcID, err)
	}
	return nil
}
