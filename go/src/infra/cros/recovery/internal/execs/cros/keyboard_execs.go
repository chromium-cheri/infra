// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	_ "embed"
	"os"
	"path"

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
	// The path at which this keyboard hex will be created so that it
	// can be copied over to DUT.
	keyboardHexPath := path.Join("/tmp", "keyboard.hex")
	if err := os.WriteFile(keyboardHexPath, b, 0666); err != nil {
		return errors.Annotate(err, "transfer keyboard hex").Err()
	}
	log.Debugf(ctx, "Transfer Keyboard Hex: copied data/keyboard.hex to %s locally.", keyboardHexPath)
	// The same path will be used on the source as well as the
	// destination side.
	return info.RunArgs.Access.CopyFileTo(ctx, &tlw.CopyRequest{
		Resource:        info.RunArgs.ResourceName,
		PathSource:      keyboardHexPath,
		PathDestination: keyboardHexPath,
	})
}

func init() {
	execs.Register("transfer_keyboard_hex", transferKeyboardHexExec)
}
