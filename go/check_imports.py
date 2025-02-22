#!/usr/bin/env python3
# Copyright 2025 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import itertools
import os
import re
import subprocess
import sys
import textwrap

from pathlib import Path
from typing import Iterable

luci_deps = [
  "github.com/op/go-logging", # <= go.chromium.org/luci/logging
  "github.com/envoyproxy/",
  "github.com/go-git/",
  "github.com/julienschmidt/httprouter",
  "github.com/klauspost/compress",
]

GROUPS: dict[str, list[str]] = {
  # LUCI libraries
  '$luci': [
    'go.chromium.org/luci',
  ] + luci_deps,

  # All infra modules (including LUCI)
  '$infra': [
    'go.chromium.org/',
  ] + luci_deps,

  # First-party (Google-owned) modules
  '$google': [
    "cel.dev/expr",
    "cloud.google.com/",
    "github.com/bazelbuild/",
    "github.com/golang/",
    "github.com/google/",
    "github.com/googleapis/",
    "github.com/GoogleCloudPlatform/",
    "golang.org/",
    "google.golang.org/",
  ],

  # Common Googler/Xoogler modules
  '$google_ext': [
    "github.com/danjacques/gofslock",
    "github.com/maruel/subcommands",
  ]+[ # deps
    "github.com/texttheater/golang-levenshtein", # <= github.com/maruel/subcommands
  ],

  '$opencensus': [
    "go.opencensus.io",
    "github.com/census-instrumentation/opencensus-proto",
  ] + [
    "github.com/felixge/httpsnoop", # <= github.com/census-instrumentation/opencensus-proto
  ],

  '$otel': [
    "go.opentelemetry.io/",
  ] + [
    "github.com/go-logr/",  # <= go.opentelemetry.io/
  ],
}


EPILOG_DOC = textwrap.dedent('''
The mod.allow format is quite simple:
  * Blank lines and lines starting with # are skipped
  * All other lines are either:
    * A group (starting with $). See below for known groups.
    * A module (a Go module name like 'cel.dev/expr')
    * A module prefix (a partial Go module name ending with '/',
      like 'cloud.google.com')

The following groups are available in mod.allow files:

  $luci - go.chromium.org/luci and common dependencies of this.
  $infra - go.chromium.org/ and common dependencies of this.
  $google - Google official modules.
  $google_ext - Common Googler/Xoogler unofficial modules.
  $opencensus - OpenCensus and dependencies.
  $otel - OpenTelemetry and dependencies.

Recommended procedure to add mod.allow:

  1. `touch mod.allow` in the package you want to check.
     Typically this will be a 'main' package for some actual
     built executable, but this will work on intermediate
     library packages, too.
  2. Run `check_imports.py --fix`. This will populate the
     'mod.allow' file, prefering well-known groups first,
     and single modules for everything else.
  3. Review 'mod.allow' contents and edit (e.g. replace
     individual modules with appropriate prefixes).
  4. Commit these.

Why add a mod.allow file at all?

The rationale here is that infra.git (and luci-go) are both quite
large Go modules with lots of different functionality, libraries
and programs. This script allows us to restrict particular programs
to a limited set of allowed modules to prune this down over time,
or at least to ensure that the list does not grow via changes in
transitive dependencies without additional review.
''')


def patternsToRe(*patterns: Iterable[str]) -> re.Pattern:
  pattern = ")|(".join(set(itertools.chain(*patterns)))
  return re.compile(f'({pattern})')


GROUPS_RE = {key: patternsToRe(value) for key, value in GROUPS.items()}


def parsePattern(pattern: str) -> list[str]:
  if pattern.startswith('$'):
    try:
      return GROUPS[pattern]
    except KeyError as ex:
      raise ValueError(f'Unknown group {pattern!r}.') from ex

  if pattern.endswith('/'):
    return [f'{pattern}.*']
  return [pattern]


def parseModAllow(path: Path) -> tuple[re.Pattern, set[str]]:
  # Find out the module that `path` is in - this will always be allowed.
  cur_module = subprocess.check_output(
      ['go', 'list', '-f', '{{.Module.Path}}'],
      cwd=path.parent,
      encoding='utf-8',
  ).strip()
  # Parse mod.allow, ignoreing blank lines and lines starting with #.
  # If the line is $group,
  patterns = [
    cleanLine for line in path.read_text(encoding='utf-8').splitlines()
    if (cleanLine := line.strip()) and not cleanLine.startswith('#')
  ]
  groupsUsed = set(line[1:] for line in patterns if line.startswith('$'))
  return patternsToRe(
    [cur_module],
    *(parsePattern(p) for p in patterns),
  ), groupsUsed


def main(argv: list[str]):
  parser = argparse.ArgumentParser(
      description=(
        "Checks that Go packages with `mod.allow` files do not transitively\n"
        "rely on modules not listed."
      ),
      epilog=EPILOG_DOC,
      formatter_class=argparse.RawDescriptionHelpFormatter,
  )
  parser.add_argument(
      '--fix', action='store_true',
      help='If provided, check_imports will append missing rules.')
  parser.add_argument(
      'root_path', default='.', nargs='?',
      help=(
        'The root directory to explore for mod.allow files. '
        'Uses cwd by default.'))

  args = parser.parse_args(argv[1:])

  failed = False

  found: set[Path] = set()
  for dirpath, _, filenames in os.walk(args.root_path):
    if 'mod.allow' in filenames:
      found.add(Path(dirpath)/'mod.allow')

  for path in found:
    try:
      patternRE, groupsUsed = parseModAllow(path)
    except Exception as ex:
      raise ValueError(f'while parsing {path}') from ex

    disallowed = []
    to_add = set()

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
      if patternRE.match(mod):
        continue
      else:
        for group, groupRE in GROUPS_RE.items():
          if group in groupsUsed:
            continue
          if groupRE.match(mod):
            to_add.add(group)
            break
        else:
          to_add.add(mod)

        failed = True
        disallowed.append(mod)

    if disallowed:
      print(f'in {path}, disallowed modules:')
      for mod in disallowed:
        print(f'  {mod}')

      to_add_sorted = sorted(to_add)
      message = "adding" if args.fix else "consider adding"
      print(f'in {path}, {message}:\n  ', '\n  '.join(to_add_sorted), sep='')

      if args.fix:
        with open(path, mode='a', encoding='utf-8') as f:
          f.write('\n'.join(to_add_sorted))

  return 1 if not args.fix and failed else 0


if __name__ == '__main__':
  sys.exit(main(sys.argv))
