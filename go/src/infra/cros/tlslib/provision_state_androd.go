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
	"encoding/json"
	"errors"
	"fmt"
	"infra/cros/tlslib/adb"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/hardcoded/chromeinfra"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
)

const (
	// TODO: move to cli parameter
	gmsCorecCipdPath            = "experimental/jonfan_at_google_com"
	durationWaitForDevice       = 10 * time.Second
	durationWaitForDeviceReboot = 60 * time.Second
)

var (
	versionTagRegex = regexp.MustCompile(`^version_code:(\d*)`)

	// custom errors
	errAPKVersionAlreadyInstalled = errors.New("APK version already installed")
	errMoreThanOneAPKInZip        = fmt.Errorf("More than one APK in zip")
)

type provisionAndroidState struct {
	tlsServer             *Server
	sshClient             *ssh.Client
	labStationName        string
	phoneSerialNo         string
	currentGMSCoreVersion int
	gmsCorePath           string
	gmsCoreChannel        string
	gmsCoreVersion        string //TODO: INt
	device                *adb.Device
}

type androidDeviceProperties struct {
	buildType adb.GmsCoreBuildType
	arch      adb.GmsCoreArchitecture
	dpi       adb.GmsCoreScreenDensity
}

type gmsCoreApkMetadata struct {
	FileId        string `json:"file_id"`
	FileName      string `json:"file_name"`
	JniCompressed bool   `json:"jni_compressed"`
	Locales       string `json:"locales"`
	MinSDK        int    `json:"min_sdk"`
	Region        string `json:"region"`
	Size          int    `json:"size"`
	TargetSDK     int    `json:"target_sdk"`
	VersionCode   int    `json:"version_code"`
	VersionName   string `json:"version_name"`
}

func newProvisionAndroidState(tlsServer *Server, req *tls.ProvisionAndroidRequest) (*provisionAndroidState, error) {
	// TODO: (jonfan) what flags to expose to flash android and gmscore?
	// TODO: (jonfan) Validate input
	p := &provisionAndroidState{
		tlsServer:      tlsServer,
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
	c, err := p.tlsServer.clientPool.GetContext(ctx, addr)
	if err != nil {
		return nil, fmt.Errorf("connect: LabStation unreachable, %w", err)
	}
	p.sshClient = c

	// TODO (jonfan): move to (p *provisionAndroidState) disconnect which offers more flexibility on clean up.
	disconnect := func(c *ssh.Client) func() {
		return func() {
			p.tlsServer.clientPool.Put(addr, c)
		}
	}(p.sshClient)
	return disconnect, nil
}

// provisionAndroid will provisionAndroid the OS, but on failure it will set op.Result to longrunning.Operation_Error
// and return the same error message
func (p *provisionAndroidState) provisionAndroid(ctx context.Context) error {
	var err error
	log.Println("provisionAndroid: start")

	// Restart ADB server
	if err := adb.LaunchADBServer(ctx, p.sshClient); err != nil {
		return fmt.Errorf("provisionAndroid: failed to start ADB server: %v", err)
	}

	// Ensure that ADB has access to the device for provisioning
	p.device, err = adb.WaitForDevice(ctx, p.sshClient,
		func(device *adb.Device) bool { return device.Serial == p.phoneSerialNo }, durationWaitForDevice)

	if err != nil {
		return fmt.Errorf("provisionAndroid: failed to find phone with serial: %s: %v", p.phoneSerialNo, err)
	}

	// Store current GMSCore version
	p.currentGMSCoreVersion, _ = p.device.GMSCoreVersion(ctx)

	if err := p.provisionGMSCore(ctx); err != nil {
		return fmt.Errorf("provisionAndroid: failed to provision gmsCore: %w", err)
	}
	return nil
}

func (p *provisionAndroidState) provisionGMSCore(ctx context.Context) error {
	log.Println("provisionGMSCore: start")

	workdir, err := ioutil.TempDir("", "cipd_download")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(workdir)

	path, metadata, err := p.downloadGMSCoreApk(ctx, workdir)

	if err == errAPKVersionAlreadyInstalled {
		log.Printf("provisionGMSCore: Desired version %d  is already installed", p.currentGMSCoreVersion)
		return nil
	}
	log.Printf("provisionGMSCore: TODO metadata %v", metadata)

	if err != nil {

		return fmt.Errorf("provisionGMSCore: failed to find the GMSCorePath: %w", err)
	}

	// Copy apk to labstation
	remotePath, err := copyFileToServer(ctx, p.sshClient, path, "")
	if err != nil {
		return fmt.Errorf("provisionGMSCore: failed to copy file from %s to server: %w", path, err)
	}
	defer removeFileFromServer(ctx, p.sshClient, remotePath)

	if err := p.installApk(ctx, remotePath); err != nil {
		return fmt.Errorf("provisionGMSCore: failed to install APK: %v", err)
	}
	return nil
}

func (p *provisionAndroidState) getAndroidDeviceProperties(ctx context.Context) (androidDeviceProperties, error) {
	// sdkVersion, err := getSDKVersion(ctx, p.sshClient, p.phoneSerialNo)
	sdkVersion, err := p.device.SDKVersion(ctx)
	if err != nil {
		return androidDeviceProperties{}, fmt.Errorf("getApkLocation: failed to get sdkVersion: %s", err)
	}

	buildType, err := adb.GetGmsCoreBuildType(ctx, sdkVersion)
	if err != nil {
		return androidDeviceProperties{}, fmt.Errorf("getApkLocation: failed to get GmsCore BuildType: %s", err)
	}

	arch, err := p.device.GetGmsCoreArchitecture(ctx)
	if err != nil {
		return androidDeviceProperties{}, fmt.Errorf("getApkLocation: failed to get GmsCore Architecture: %s", err)
	}

	dpi := adb.DENSITY_ALLDPI

	return androidDeviceProperties{buildType: buildType, arch: arch, dpi: dpi}, nil
}

func (p *provisionAndroidState) downloadGMSCoreApk(ctx context.Context, workdir string) (string, gmsCoreApkMetadata, error) {
	log.Printf("downloadGMSCoreApk")

	// Create CIPD client.
	opts := cipd.ClientOptions{
		ServiceURL: chromeinfra.CIPDServiceURL,
		Root:       workdir,
	}
	cipdClient, err := cipd.NewClientFromEnv(ctx, opts)
	if err != nil {
		return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to create CIPD client: %w", err)
	}
	defer func() {
		cipdClient.Close(ctx)
	}()

	// get android device properties for checking gmscore apk compatibility
	deviceProps, err := p.getAndroidDeviceProperties(ctx)
	if err != nil {
		return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to get Android device properties: %w", err)
	}

	if p.gmsCorePath != "" {
		// skip check with android device and file naming compatibility, assuming that user know what they are doing.
		version := ""
		pkg := p.gmsCorePath
		pin, err := cipdClient.ResolveVersion(ctx, pkg, version)
		if err != nil {
			return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to resolve version. PackageName: %s Version %s: %w", pkg, version, err)
		}

		newVersion, err := getVersionFromCIPDPin(ctx, cipdClient, pin)
		if p.currentGMSCoreVersion == newVersion {
			return "", gmsCoreApkMetadata{}, errAPKVersionAlreadyInstalled
		}

		return downloadGMSCoreApkFromCIPDPin(ctx, cipdClient, pin, workdir)
	}
	if p.gmsCoreVersion != "" {
		// version based lookup

		newVersion, _ := strconv.Atoi(p.gmsCoreVersion)
		if p.currentGMSCoreVersion == newVersion {
			return "", gmsCoreApkMetadata{}, errAPKVersionAlreadyInstalled
		}

		// List recursively for package under gmscore root
		// This 2 level lookup is potentially a performance problem.
		// In reality, the android compatibility check should filter out most of the secondary
		// lookup.
		// TODO: Consider build index or update a second copy with different index
		// It will include everything from all tracks
		packages, err := cipdClient.ListPackages(ctx, gmsCorecCipdPath, true, false)
		if err != nil {
			return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to list packages for %s: %w", gmsCorecCipdPath, err)
		}
		versionTag := fmt.Sprintf("version_code:%s", p.gmsCoreVersion)
		tags := []string{versionTag}

		for i, pkg := range packages {
			fmt.Println(i, pkg)

			// verify if anadroid device properties is compatible with the name
			compatible, err := p.isCompatible(ctx, pkg, deviceProps)
			if err != nil {
				continue
			}

			if compatible {
				// search for package with that version number
				fmt.Printf("matched %s, search for version: %s\n", pkg, p.gmsCoreVersion)

				pins, err := cipdClient.SearchInstances(ctx, pkg, tags)

				if err != nil || len(pins) < 1 {
					continue
				}

				pin := pins[0]

				apkFileName, metadata, err := downloadGMSCoreApkFromCIPDPin(ctx, cipdClient, pin, workdir)
				if err == errMoreThanOneAPKInZip {
					// Warn and move onto next artifact
					continue
				}
				return apkFileName, metadata, nil
			}

		}

	}
	if p.gmsCoreChannel != "" {
		log.Printf("downloadGMSCoreApk: 	buildType, arch, dpi: %v", deviceProps)

		gmsCoreCipdPath := fmt.Sprintf("%s/%s", gmsCorecCipdPath, p.gmsCoreChannel)

		// List packages under track
		packages, err := cipdClient.ListPackages(ctx, gmsCoreCipdPath, false, false)
		if err != nil {
			return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to list packages for %s: %w", gmsCoreCipdPath, err)
		}
		for i, pkg := range packages {
			fmt.Println(i, pkg)
			// match against android devices property
			compatible, err := p.isCompatible(ctx, pkg, deviceProps)
			if err != nil {
				continue
			}

			if compatible {
				// TODO: (jonfan) expose this provisioning proto
				version := "latest_stable"
				pin, err := cipdClient.ResolveVersion(ctx, pkg, version)

				newVersion, err := getVersionFromCIPDPin(ctx, cipdClient, pin)
				if p.currentGMSCoreVersion == newVersion {
					return "", gmsCoreApkMetadata{}, errAPKVersionAlreadyInstalled
				}

				apkFileName, metadata, err := downloadGMSCoreApkFromCIPDPin(ctx, cipdClient, pin, workdir)
				if err == errMoreThanOneAPKInZip {
					// Warn and move onto next artifact
					continue
				}

				return apkFileName, metadata, nil
			}

		}

		return "", gmsCoreApkMetadata{}, nil

	}
	return "", gmsCoreApkMetadata{}, fmt.Errorf("downloadGMSCoreApk: No information is provided to locate GMSCore. Please specify version, path or channel.")
}

func getVersionFromCIPDPin(ctx context.Context, client cipd.Client, pin common.Pin) (int, error) {
	//TODO: Move to its own function. check version
	desc, err := client.DescribeInstance(ctx, pin, &cipd.DescribeInstanceOpts{DescribeRefs: true, DescribeTags: true})
	if err != nil {
		return 0, fmt.Errorf("failed to find tags for pin: %v: %v", pin, err)
	}
	log.Printf("PIN desc %v", desc)
	for _, tag := range desc.Tags {

		match := versionTagRegex.FindStringSubmatch(tag.Tag)
		if len(match) == 2 {
			version, _ := strconv.Atoi(match[1])
			return version, nil
		}
	}

	// if strings.HasPrefix(tag.Tag, "version_code") {
	// 	tag.Tag
	// }
	// }
	return 0, fmt.Errorf("failed to version code tag for pin: %v: %v", pin, err)
}

func downloadGMSCoreApkFromCIPDPin(ctx context.Context, client cipd.Client, pin common.Pin, workdir string) (string, gmsCoreApkMetadata, error) {
	log.Printf("downloadGMSCoreApk: PIN %v", pin)

	_, err := client.EnsurePackages(ctx, common.PinSliceBySubdir{"": {pin}}, nil)
	metadata := gmsCoreApkMetadata{}
	if err != nil {
		log.Printf("failed to download CIPD package: %v", err)
		return "", gmsCoreApkMetadata{}, fmt.Errorf("failed to download CIPD package: %w", err)
	}

	matches, err := filepath.Glob(filepath.Join(workdir, "*.apk"))

	if len(matches) != 1 {
		return "", gmsCoreApkMetadata{}, errMoreThanOneAPKInZip
	}
	apkFileName := matches[0]
	fmt.Printf("apkFileName %s\n", apkFileName)

	// read apk metadata from version.json.
	// It should be optional. in case there is no version.json, the installation
	// step will not be able to perform version check and yet it can continue
	// with the installation
	metadataArray, err := getGMSCoreMetadata(ctx, filepath.Join(workdir, "version.json"))
	if err == nil && len(metadataArray) == 1 {
		metadata = metadataArray[0]
	}

	return apkFileName, metadata, nil
}

func getGMSCoreMetadata(ctx context.Context, metadataFile string) ([]gmsCoreApkMetadata, error) {

	// read apk metadataArray from version.json.
	var metadataArray []gmsCoreApkMetadata
	file, err := ioutil.ReadFile(metadataFile)
	if err != nil {
		return metadataArray, fmt.Errorf("failed to read from file %s: %v", metadataFile, err)
	}

	if err := json.Unmarshal([]byte(file), &metadataArray); err != nil {
		return metadataArray, fmt.Errorf("failed to unmarshall version.json: %v", err)
	}
	return metadataArray, nil

}

func (p *provisionAndroidState) isCompatible(ctx context.Context, packageName string, deviceProps androidDeviceProperties) (bool, error) {
	//
	fileName := filepath.Base(packageName)
	pkgDeviceProps, err := extractDevicePropsFromName(fileName)

	if err != nil {
		return false, err
	}
	return pkgDeviceProps.buildType == deviceProps.buildType &&
		pkgDeviceProps.arch == deviceProps.arch &&
		(pkgDeviceProps.dpi == "alldpi" || pkgDeviceProps.dpi == deviceProps.dpi), nil

}

func extractDevicePropsFromName(packageName string) (androidDeviceProperties, error) {
	// extract info from package name
	// "x86_64" is a special case that breaks the tokenization logic.
	packageName = strings.Replace(packageName, "x86_64", "x86-64", -1)

	tokens := strings.Split(packageName, "_")

	// Filename convention follows this convention: gmscore_{buildType}_{arch}_{dpi}_other_suffices
	if len(tokens) < 4 {
		return androidDeviceProperties{}, errors.New("not enough tokens")
	}

	buildType, err := adb.ToGmsCoreBuildType(tokens[1])
	if err != nil {
		return androidDeviceProperties{}, err
	}
	arch, err := adb.ToGmsCoreArchitecture(tokens[2])
	if err != nil {
		return androidDeviceProperties{}, err
	}
	dpi, err := adb.ToGmsCoreScreenDensity(tokens[3])
	if err != nil {
		return androidDeviceProperties{}, err
	}

	return androidDeviceProperties{buildType: buildType, arch: arch, dpi: dpi}, nil
}

func (p *provisionAndroidState) installApk(ctx context.Context, path string) error {
	log.Printf("installApk: start %s", path)

	if err := p.device.Install(ctx, path, adb.InstallOptionReplaceApp, adb.InstallOptionAllowVersionDowngrade); err != nil {
		return fmt.Errorf("installApk: failed to install apk from %s: %v", path, err)
	}
	if err := p.device.Reboot(ctx); err != nil {
		return fmt.Errorf("installApk: failed to reboot android device %s: %v", p.device.Serial, err)
	}

	// `adb reboot` returns right away and sometimes it takes 60 seconds for the device to boot up..
	if _, err := adb.WaitForDevice(ctx, p.sshClient,
		func(device *adb.Device) bool { return device.Serial == p.phoneSerialNo }, durationWaitForDeviceReboot); err != nil {
		return fmt.Errorf("installApk: failed to connect to device %s after rebooting: %v", p.device.Serial, err)
	}

	return nil
}
