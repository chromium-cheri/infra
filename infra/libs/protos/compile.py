#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Compiles .proto files from luci-go repo."""

import itertools
import os
import re
import shutil
import subprocess
import tempfile

THIS_DIR = os.path.dirname(os.path.abspath(__file__))
INFRA_ROOT = os.path.normpath(os.path.join(THIS_DIR, '..', '..', '..'))
LUCI_GO_DIR = os.path.join(INFRA_ROOT, 'go', 'src', 'go.chromium.org', 'luci')
COMPONENTS_TOOLS_DIR = os.path.join(
    INFRA_ROOT, 'luci', 'appengine', 'components', 'tools'
)
RPC_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'grpc', 'proto')
COMMON_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'common', 'proto')
BUILDBUCKET_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'buildbucket', 'proto')
CQ_PROTO_DIRS = [
    os.path.join(LUCI_GO_DIR, 'cq', 'api', 'config', 'v2'),
    os.path.join(LUCI_GO_DIR, 'cq', 'api', 'recipe', 'v1'),
]
SWARMING_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'swarming', 'proto', 'api')


def find_files(path, suffix=''):
  return [os.path.join(path, f) for f in os.listdir(path) if f.endswith(suffix)]


def find_proto_files(path):
  return find_files(path, suffix='.proto')


def main():
  proto_files = itertools.chain.from_iterable(map(find_proto_files, [
    BUILDBUCKET_PROTO_DIR,
    SWARMING_PROTO_DIR,
    COMMON_PROTO_DIR,
  ] + CQ_PROTO_DIRS))

  # Compile them.
  args = [
      'protoc',
      '-I', os.path.join(INFRA_ROOT, 'go', 'src'),
      '-I', RPC_PROTO_DIR,
      '-I', BUILDBUCKET_PROTO_DIR,
      '-I', SWARMING_PROTO_DIR,
      '-I', COMMON_PROTO_DIR,
      '--python_out', THIS_DIR,
      '--prpc-python_out', THIS_DIR,
  ]
  args.extend(proto_files)
  import pprint
  pprint.pprint(args)
  print('')

  # Include protoc-gen-prpc-python in $PATH.
  env = os.environ.copy()
  env['PATH'] = '%s%s%s' % (COMPONENTS_TOOLS_DIR, os.path.pathsep, env['PATH'])

  subprocess.check_call(args, cwd=THIS_DIR, env=env)


if __name__ == '__main__':
  main()
