# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This file validates v2 proto messages."""

import contextlib


class Error(Exception):
  """Raised on validation errors."""


class Context(object):
  """Protobuf message validation context."""

  def __init__(self):
    self.path = []

  @contextlib.contextmanager
  def enter(self, name):
    self.path.append(name)
    try:
      yield
    finally:
      self.path.pop()

  def err(self, fmt, *args):
    raise Error(self, '%s: %s' % (''.join(self.path), fmt % args))


def validate_builder_id(builder_id, ctx):
  for f in ('project', 'bucket', 'builder'):
    with ctx.enter(f):
      if not getattr(builder_id, f):
        ctx.err('not specified')


def validate_get_build_request(req, ctx):
  if req.id:
    if req.HasField('builder') or req.build_number:
      ctx.err('id is mutually exclusive with builder and build_number')
  elif req.HasField('builder') and req.build_number:
    validate_builder_id(req.builder, ctx)
  else:
    ctx.err('id or (builder and build_number) are required')
