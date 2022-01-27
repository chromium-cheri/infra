// Copyright 2022 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	ctx := context.Background()
	args := os.Args[1:]
	ctx, err := SetupNsjailLog(ctx)
	if err != nil {
		log.Fatalf("setting up logstream for nsjail: %s", err.Error())
	}
	if filepath.IsAbs(args[0]) {
		if err = RunInNsjail(ctx, args); err != nil {
			log.Fatalf("running command: %s", err.Error())
		}
	} else if strings.Contains(args[0], "/") || strings.HasPrefix(args[0], "./") {
		absCmd, err := filepath.Abs(args[0])
		args[0] = absCmd
		if err != nil {
			log.Fatalf("obtaining absolute path: ")
		}
		if err = RunInNsjail(ctx, args); err != nil {
			log.Fatalf("running command: %s", err.Error())
		}
	} else {
		cmdPath, err := exec.LookPath(args[0])
		if err != nil {
			log.Fatalf("resolving command path: ")
		}
		args[0] = cmdPath
		if err = RunInNsjail(ctx, args); err != nil {
			log.Fatalf("running command: %s", err.Error())
		}
	}

}
