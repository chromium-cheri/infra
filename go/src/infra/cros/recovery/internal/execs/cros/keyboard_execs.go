// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	_ "embed"
	"os"
	"path"
	"strconv"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

//go:embed data/keyboard.hex
var b []byte

// transferKeyboardHexExec transfers the keyboard hex file to the DUT
// for flashing firmware.
func transferKeyboardHexExec(ctx context.Context, info *execs.ExecInfo) error {
	// The path at which the embedded keyboard hex will be created so
	// that it can be copied over to DUT.
	keyboardHexSrcDir := path.Join("/tmp", strconv.Itoa(os.Getpid()))
	if err := os.MkdirAll(keyboardHexSrcDir, os.ModePerm); err != nil {
		return errors.Annotate(err, "transfer keybaord hex").Err()
	}
	keyboardHexSrcPath := path.Join(keyboardHexSrcDir, "keyboard.hex")
	if err := os.WriteFile(keyboardHexSrcPath, b, 0666); err != nil {
		return errors.Annotate(err, "transfer keyboard hex").Err()
	}
	log.Debugf(ctx, "Transfer Keyboard Hex: copied keyboard.hex to %q locally.", keyboardHexSrcPath)
	// The destination file is a pre-decided location on the DUT that
	// will be used by the dfu-programmer command.
	keyboardHexDestPath := path.Join("/tmp", "keyboard.hex")
	log.Debugf(ctx, "Transfer Keybaord Hex: destination path is :%q", keyboardHexDestPath)
	return info.RunArgs.Access.CopyFileTo(ctx, &tlw.CopyRequest{
		Resource:        info.RunArgs.ResourceName,
		PathSource:      keyboardHexSrcPath,
		PathDestination: keyboardHexDestPath,
	})
}

func init() {
	execs.Register("transfer_keyboard_hex", transferKeyboardHexExec)
}
