// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/pkg/errors"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/side_effects"
	"infra/libs/skylab/sideeffects"

	"infra/cmd/skylab_swarming_worker/internal/annotations"
)

// dropSideEffectsConfig confirms that "content" contains a valid
// side_effects.Config JSONpb string and writes it to
// <dir>/side_effects_config.json.
func dropSideEffectsConfig(content string, dir string, logdogOutput io.Writer) error {
	annotations.SeedStep(logdogOutput, "Write side_effects_config.json")
	annotations.StepCursor(logdogOutput, "Write side_effects_config.json")
	annotations.StepStarted(logdogOutput)
	defer annotations.StepClosed(logdogOutput)

	fmt.Fprintf(logdogOutput, "Validating side_effects.Config JSONpb:\n%s\n", content)

	var c side_effects.Config

	u := jsonpb.Unmarshaler{AllowUnknownFields: true}

	if err := u.Unmarshal(strings.NewReader(content), &c); err != nil {
		return announceSideEffectsError(err, logdogOutput)
	}

	if err := sideeffects.ValidateConfig(&c); err != nil {
		return announceSideEffectsError(err, logdogOutput)
	}

	f := filepath.Join(dir, sideeffects.ConfigFileName)
	fmt.Fprintf(logdogOutput, "Writing side_effects.Config to %s", f)

	if err := ioutil.WriteFile(f, []byte(content), 0644); err != nil {
		return announceSideEffectsError(err, logdogOutput)
	}

	return nil
}

func announceSideEffectsError(err error, logdogOutput io.Writer) error {
	err = errors.Wrap(err, "drop side_effects.Config")
	annotations.StepException(logdogOutput)
	fmt.Fprint(logdogOutput, err.Error())
	return err
}
