#!/usr/bin/env python
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Copies .proto files from buildbucket Go.

This ugly script copies files from
../../../go/src/go.chromium.org/luci/buildbucket/proto/
to this dir and modifies them to make them usable from Python.

The reason they are not usable as is is cproto requires protos in Go to use
go-style absolute import paths, e.g.
  import "github.com/user/repo/path/to/file.proto"
which results in Python import
  import github.com.user.repo.path.to.file
"""

import os
import re
import subprocess
import shutil
import tempfile

THIS_DIR = os.path.dirname(os.path.abspath(__file__))

LUCI_GO_DIR = os.path.normpath(
    os.path.join(
        THIS_DIR,
        *('../../../../go/src/go.chromium.org/luci').split('/')
    )
)
RPC_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'grpc', 'proto')
BUILDBUCKET_PROTO_DIR = os.path.join(LUCI_GO_DIR, 'buildbucket', 'proto')


def modify_proto(src, dest):
  with open(src) as f:
    contents = f.read()

  # Rewrite imports.
  contents = re.sub(
      r'import "go\.chromium\.org/luci/buildbucket/proto/([^"]+)";',
      r'import "\1";', contents
  )

  with open(dest, 'w') as f:
    f.write(contents)


def find_files(path, suffix=''):
  return [f for f in os.listdir(path) if f.endswith(suffix)]


def main():
  tmpd = tempfile.mkdtemp(suffix='buildbucket-proto')

  # Rewrite import paths in proto files.
  proto_subdirs = ['.', './config']
  modified_proto_files = []
  for subdir in proto_subdirs:
    src_dir = os.path.join(BUILDBUCKET_PROTO_DIR, subdir)
    dest_dir = os.path.join(tmpd, subdir)

    if not os.path.isdir(dest_dir):
      os.makedirs(dest_dir)

    # Copy modified .proto files into temp dir.
    for f in find_files(src_dir, suffix='.proto'):
      src_f = os.path.join(src_dir, f)
      dest_f = os.path.join(dest_dir, f)
      modify_proto(src_f, dest_f)
      modified_proto_files.append(dest_f)

  # Compile them.
  args = [
      'protoc',
      '-I',
      RPC_PROTO_DIR,
      '-I',
      tmpd,
      '--python_out=.',
      '--prpc-python_out=.',
  ] + modified_proto_files
  subprocess.check_call(args, cwd=tmpd)

  # Copy _pb2.py files to the buildbucket/proto dir.
  for subdir in proto_subdirs:
    src_dir = os.path.join(tmpd, subdir)
    dest_dir = os.path.join(THIS_DIR, subdir)

    # Remove all _pb2.py and .pyc from the dest dir
    for fname in os.listdir(dest_dir):
      if fname.endswith(('_pb2.py', '.pyc')):
        os.remove(os.path.join(dest_dir, fname))

    # Copy _pb2.py files to dest dir.
    for f in find_files(src_dir, suffix='_pb2.py'):
      shutil.copyfile(os.path.join(src_dir, f), os.path.join(dest_dir, f))

if __name__ == '__main__':
  main()
