// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package scandeps is scandeps subcommand for debugging scandeps.
package scandeps

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"infra/build/siso/build/buildconfig"
	"infra/build/siso/build/ninjabuild"
	"infra/build/siso/flags"
	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/scandeps"
)

const usage = `run scandeps

 $ siso scandeps -C <dir> -req '<json scandeps request>'

<json scandeps request> can be found in siso.INFO log
for "scandeps failed Request". you can copy-and-paste
the json string from the log.
Or you can manually construct json string of
infra/build/siso/scandeps.Request.
`

func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("metricscmp", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "%s\n", usage)
		fs.PrintDefaults()
	}
	var reqString string
	fs.StringVar(&reqString, "req", "", "json format of scandeps request")
	err := fs.Parse(args)
	if err != nil {
		return err
	}
	if len(args) != 0 {
		fs.Usage()
		return fmt.Errorf("arguments provided but not expected")
	}

	if reqString == "" {
		return fmt.Errorf("missing req: %w", flag.ErrHelp)
	}
	var req scandeps.Request
	err = json.Unmarshal([]byte(reqString), &req)
	if err != nil {
		return err
	}
	fmt.Printf("request=%#v\n", req)
	inputDeps, err := loadInputDeps(ctx, flags.WorkDir)
	if err != nil {
		return err
	}
	clog.Infof(ctx, "input_deps=%q\n", inputDeps)

	execRoot, err := os.Getwd()
	if err != nil {
		return err
	}
	hashFS, err := hashfs.New(ctx, nil)
	if err != nil {
		return err
	}

	s := scandeps.New(hashFS, inputDeps)

	result, err := s.Scan(ctx, execRoot, req)
	if err != nil {
		return err
	}
	for _, r := range result {
		fmt.Println(r)
	}
	return nil
}

func loadInputDeps(ctx context.Context, dir string) (map[string][]string, error) {
	buf, err := os.ReadFile(filepath.Join(dir, ".siso_config"))
	if err != nil {
		return nil, err
	}
	var stepConfig ninjabuild.StepConfig
	err = json.Unmarshal(buf, &stepConfig)
	if err != nil {
		return nil, fmt.Errorf("load %s/.siso_config: %w", dir, err)
	}
	inputDeps := stepConfig.InputDeps

	buf, err = os.ReadFile(filepath.Join(dir, ".siso_filegroups"))
	if err != nil {
		return nil, err
	}
	var filegroups buildconfig.Filegroups
	err = json.Unmarshal(buf, &filegroups)
	if err != nil {
		return nil, fmt.Errorf("load %s/.filegroups: %w", dir, err)
	}
	for k, v := range filegroups.Filegroups {
		inputDeps[k] = v
	}
	return inputDeps, nil
}
