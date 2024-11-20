// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package version provides a wrapper over version service to simplify usage in recovery lib.
package version

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	lab_platform "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/models"
	"infra/cros/recovery/scopes"
	"infra/cros/recovery/tlw"
	"infra/cros/stableversion/keys"
)

// versionKeyType is a unique type for a context key.
type keyType string

const (
	// contextKey is key to access to logger from context.
	ctxKey     keyType = "recovery_version"
	versionKey keyType = "recovery_version_data"
)

// VersionClient is a client that provide access to read recovery versions by RPC call.
type VersionClient interface {
	GetRecoveryVersion(ctx context.Context, in *fleet.GetRecoveryVersionRequest, opts ...grpc.CallOption) (*fleet.GetRecoveryVersionResponse, error)
}

// WithClient sets VersionClient to the context.
// If Client is not provided process will be finished with panic.
func WithClient(ctx context.Context, c VersionClient) context.Context {
	if c == nil {
		panic("client is not provided")
	}
	return context.WithValue(ctx, ctxKey, c)
}

// GetClient VersionClient from context.
func GetClient(ctx context.Context) VersionClient {
	if c, ok := ctx.Value(ctxKey).(VersionClient); ok {
		return c
	}
	return nil
}

func storeVersion(ctx context.Context, k keys.Builder, c Data) {	
	scopes.PutConfigParam(ctx, k.String(), c)
}

// GetClient VersionClient from context.
func GetClient(ctx context.Context) VersionClient {
	if c, ok := ctx.Value(ctxKey).(VersionClient); ok {
		return c
	}
	return nil
}

// Data provides access to versions data.
type Data interface {
	GetOsVersion() string
	GetOsImagePath() string
	GetFirmwareRoVersion() string
	GetFirmwareRoImagePath() string
}

// Type convert string to VersionType.
func Type(t string) tlw.VersionRequest_VersionType {
	t = strings.ToUpper(t)
	if t, ok := tlw.VersionRequest_VersionType_value[t]; ok {
		vt := tlw.VersionRequest_VersionType(t)
		if vt != tlw.VersionRequest_UNSPECIFIED {
			return vt
		}
	}
	return tlw.VersionRequest_CROS
}

// ByDut finds version for DUT.
func ByDut(ctx context.Context, dut *tlw.Dut) (Data, error) {
	if dut == nil {
		return nil, errors.Reason("version by dut: dut is not provided").Err()
	}
	deviceType := fixDeviceType(tlw.VersionRequest_UNSPECIFIED, dut.Name)
	pools := dut.ExtraAttributes[tlw.ExtraAttributePools]
	v, err := version(ctx, dut.Name, deviceType, dut.GetBoard(), dut.GetModel(), pools)
	return v, errors.Annotate(err, "version by dut").Err()
}

// ByHostname finds version by device-name.
func ByHostname(ctx context.Context, deviceType tlw.VersionRequest_VersionType, deviceName string) (Data, error) {
	if deviceName == "" {
		return nil, errors.Reason("version by hostname: device name is empty").Err()
	}
	deviceType = fixDeviceType(deviceType, deviceName)
	log.Debugf(ctx, "Version by hostname: device type: %v", deviceType)
	v, err := version(ctx, deviceName, deviceType, "", "", nil)
	return v, errors.Annotate(err, "version by hostname").Err()
}

// ByDetails finds version by board, model and pools info.
func ByDetails(ctx context.Context, deviceType tlw.VersionRequest_VersionType, board, model string, pools []string) (Data, error) {
	if board == "" || model == "" {
		return nil, errors.Reason("version by details: board or model is empty").Err()
	}
	deviceType = fixDeviceType(deviceType, "")
	v, err := version(ctx, "", deviceType, board, model, pools)
	return v, errors.Annotate(err, "version by details").Err()
}

func version(ctx context.Context, deviceName string, deviceType tlw.VersionRequest_VersionType, board, model string, pools []string) (rData Data, _ error) {
	c := GetClient(ctx)
	if c == nil {
		return nil, errors.Reason("version: client not found").Err()
	}
	defer fund(){
	if rData != nil {
		keys.New(req.DeviceType, board, model, pool)
	}
	}()
	if lfd := localDirPath(); lfd != "" && board != "" && model != "" {
		return readLocalStableVersion(ctx, lfd, board, model)
	}
	req := &fleet.GetRecoveryVersionRequest{
		DeviceType: strings.ToLower(deviceType.String()),
		DeviceName: deviceName,
		Board:      board,
		Model:      model,
		Pools:      pools,
	}
	log.Debugf(ctx, "Version uses device type: %q", req.GetDeviceType())
	res, err := c.GetRecoveryVersion(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, errors.Reason("version: record not found").Err()
		}
		return nil, errors.Annotate(err, "version").Err()
	}
	v := res.GetVersion()
	if v == nil || v.GetOsVersion() == "" {
		return nil, errors.Reason("version: version is empty").Err()
	}	
	return v, nil
}

func fixDeviceType(deviceType tlw.VersionRequest_VersionType, deviceName string) tlw.VersionRequest_VersionType {
	if deviceType == tlw.VersionRequest_UNSPECIFIED {
		deviceType = tlw.VersionRequest_CROS
	}
	if deviceType == tlw.VersionRequest_CROS && strings.HasSuffix(deviceName, "-tablet") {
		deviceType = tlw.VersionRequest_TABLET
	}
	return deviceType
}

func localDirPath() string {
	return os.Getenv("DRONE_RECOVERY_VERSIONS_DIR")
}

func readLocalStableVersion(ctx context.Context, localdir, board, model string) (Data, error) {
	if localdir == "" {
		return nil, fmt.Errorf("read local stable-version: recovery versions directory not set")
	}
	if board == "" || model == "" {
		return nil, fmt.Errorf("read local stable-version: board or model is empty")
	}
	svFilePath := fmt.Sprintf("%s%s-%s.json", localdir, board, model)
	svFile, err := os.Open(svFilePath)
	if err != nil {
		return nil, errors.Annotate(err, "read local stable-version: failed to open file %q", svFilePath).Err()
	}
	defer svFile.Close()

	svByteArr, err := io.ReadAll(svFile)
	if err != nil {
		return nil, errors.Annotate(err, "read local stable-version: failed to read file %q", svFilePath).Err()
	}

	rv := models.RecoveryVersion{}
	err = json.Unmarshal(svByteArr, &rv)
	if err != nil {
		return nil, errors.Annotate(err, "get local stable-version %q: cannot parse stable version file", svFilePath).Err()
	}
	return &lab_platform.StableVersion{
		OsVersion:           rv.GetOsImage(),
		OsImagePath:         fmt.Sprintf("%s-release/%s", board, rv.GetOsImage()),
		FirmwareRoVersion:   rv.GetFwVersion(),
		FirmwareRoImagePath: rv.GetFwImage(),
	}, nil
}
