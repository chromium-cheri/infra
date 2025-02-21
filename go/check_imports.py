#!/usr/bin/env python3
# Copyright 2025 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import subprocess
import sys
import re
import itertools

from pathlib import Path

ALWAYS_ALLOWED = [
  # Infra modules
  "go.chromium.org/",
  "github.com/op/go-logging", # <= go.chromium.org/luci

  # First-party (Google-owned) modules
  "cloud.google.com/",
  "github.com/golang/",
  "github.com/google/",
  "github.com/googleapis/",
  "github.com/GoogleCloudPlatform/",
  "golang.org/",
  "google.golang.org/",
  "cel.dev/expr",
  "github.com/bazelbuild/",

  # Common Googler/Xoogler modules
  "github.com/danjacques/gofslock",
  "github.com/maruel/subcommands",
  "github.com/texttheater/golang-levenshtein", # <= github.com/maruel/subcommands

  # Common and well-known modules.
  "github.com/census-instrumentation/opencensus-proto",
  "github.com/felixge/httpsnoop", # <= github.com/census-instrumentation/opencensus-proto

  "go.opentelemetry.io/",
  "github.com/go-logr/",  # <= go.opentelemetry.io/

  "github.com/envoyproxy/",
  "github.com/go-git/",
  "github.com/julienschmidt/httprouter",
  "github.com/klauspost/compress",
  "go.opencensus.io",
  "gopkg.in/yaml.v2",
  "gopkg.in/yaml.v3",

  # TODO(crbug.com/398136431): this is archived, remove and replace with
  # https://pkg.go.dev/os#UserHomeDir.
  "github.com/mitchellh/go-homedir",
]

SCRIPT_DIR = Path(__file__).parent


def dotstar(pattern: str) -> str:
  if pattern.endswith('/'):
    return f'{pattern}.*'
  return pattern


def main(argv: list[str]):
  root_path = SCRIPT_DIR/'src'
  if len(argv) > 1:
    root_path = argv[1]

  failed = False

  found: set[Path] = set()
  for dirpath, _, filenames in os.walk(root_path):
    if 'mod.allow' in filenames:
      found.add(Path(dirpath)/'mod.allow')

  for path in found:
    patterns = itertools.chain(
        ALWAYS_ALLOWED,
        (line.strip() for line in path.read_text(encoding='utf-8').splitlines())
    )
    pattern = ")|(".join(dotstar(p) for p in patterns)
    patternRE = re.compile(f'({pattern})')

    disallowed = []

    output = sorted(set((
        line.strip() for line in
        subprocess.check_output(
            ['go', 'list', '-deps', '-f', '{{ if .Module }}{{.Module.Path}}{{end}}'],
            cwd=path.parent,
            encoding='utf-8',
        ).splitlines()
    )))
    for mod in output:
      mod = mod.strip()
      if not mod or mod.startswith('#'):
        continue
      if patternRE.match(mod):
        continue
      else:
        failed = True
        disallowed.append(mod)

    if disallowed:
      print(f'in {path}, disallowed modules:')
      for mod in disallowed:
        print(f'  {mod}')

  return 1 if failed else 0


if __name__ == '__main__':
  sys.exit(main(sys.argv))
