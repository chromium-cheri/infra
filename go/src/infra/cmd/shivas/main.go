// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"io"
	"log"
	"os"

	"github.com/maruel/subcommands"

	"infra/cmd/shivas/shivasclilib"
)

func main() {
	log.SetOutput(io.Discard)
	os.Exit(subcommands.Run(shivasclilib.GetApplication(), nil))
}
