// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package firmware

import (
	"context"
	base_errors "errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/components/servo"
	"infra/cros/recovery/logger"
)

type v3Programmer struct {
	run    components.Runner
	servod components.Servod
	log    logger.Logger

	servoType *servo.ServoType
	toolName  string
}

const (
	// Number of seconds for program EC/BIOS to time out.
	firmwareProgramTimeout = 1800 * time.Second

	ecProgrammerToolName     = "flash_ec"
	ecProgrammerCmdGlob      = "flash_ec --chip=%s --image=%s --port=%d --verify --verbose"
	ecProgrammerStm32CmdGlob = "flash_ec --chip=%s --image=%s --port=%d --bitbang_rate=57600 --verify --verbose"

	apProgrammerToolName  = "futility"
	apProgrammerCmdGlob   = "futility update -i %s --servo_port=%d"
	apProgrammerWithParam = " --gbb_flags=%d"
)

func (p *v3Programmer) ProgramEC(ctx context.Context, imagePath string) error {
	if err := isImageExist(imagePath); err != nil {
		return errors.Annotate(err, "program ec").Err()
	}
	if err := isToolPresent(ctx, ecProgrammerToolName, p.run); err != nil {
		return errors.Annotate(err, "program ec").Err()
	}
	ecChip, err := p.ecChip(ctx)
	if err != nil {
		return errors.Annotate(err, "program ec").Err()
	}
	var cmd string
	if ecChip == "stm32" {
		cmd = fmt.Sprintf(ecProgrammerStm32CmdGlob, ecChip, imagePath, p.servod.GetPort())
	} else {
		cmd = fmt.Sprintf(ecProgrammerCmdGlob, ecChip, imagePath, p.servod.GetPort())
	}
	out, err := p.run.Run(ctx, cmd, firmwareProgramTimeout)
	p.log.Debug("Program EC output: \n%s", out)
	return errors.Annotate(err, "program ec").Err()
}

func (p *v3Programmer) ProgramAP(ctx context.Context, imagePath, gbbHex string) error {
	if err := isImageExist(imagePath); err != nil {
		return errors.Annotate(err, "program ec").Err()
	}
	if err := isToolPresent(ctx, apProgrammerToolName, p.run); err != nil {
		return errors.Annotate(err, "program ap").Err()
	}
	cmd := fmt.Sprintf(apProgrammerCmdGlob, imagePath, p.servod.GetPort())
	if gbbHex != "" {
		if v, err := gbbToInt(gbbHex); err != nil {
			return errors.Annotate(err, "program ap").Err()
		} else {
			cmd += fmt.Sprintf(apProgrammerWithParam, v)
		}
	}
	out, err := p.run.Run(ctx, cmd, firmwareProgramTimeout)
	p.log.Debug("Program AP output: \n%s", out)
	return errors.Annotate(err, "program ap").Err()
}

func (p *v3Programmer) ecChip(ctx context.Context) (string, error) {
	if ecChipI, err := p.servod.Get(ctx, "ec_chip"); err != nil {
		return "", errors.Annotate(err, "get ec_chip").Err()
	} else {
		return ecChipI.GetString_(), nil
	}
}

func gbbToInt(hex string) (int, error) {
	hex = strings.ToLower(hex)
	hexCut := strings.Replace(hex, "0x", "", -1)
	if v, err := strconv.ParseInt(hexCut, 16, 64); err != nil {
		return 0, errors.Annotate(err, "gbb to int").Err()
	} else {
		return int(v), nil
	}
}

func isImageExist(imagePath string) error {
	if _, err := os.Stat(imagePath); err == nil {
		// File is exist.
		return nil
	} else if base_errors.Is(err, os.ErrNotExist) {
		return errors.Annotate(err, "image %q exist: file is not exist", imagePath).Err()
	} else {
		return errors.Annotate(err, "image %q exist: fail to check", imagePath).Err()
	}
}

func isToolPresent(ctx context.Context, toolName string, r components.Runner) error {
	cmd := fmt.Sprintf("which %s", toolName)
	_, err := r.Run(ctx, cmd, 30*time.Second)
	return errors.Annotate(err, "tool %s is not found", toolName).Err()
}
