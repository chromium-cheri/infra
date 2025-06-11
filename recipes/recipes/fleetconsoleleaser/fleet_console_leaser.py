# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Lease a device via the crosfleet command line tool.

This recipe just calls crosfleet to lease a host and then exits.  It exists to
be launched by the Fleet Console UI. The Fleet Console UI is a UI, and needs a
quickly-executing RPC to begin the process of leasing a device by putting the
lease request into a queue.

The only type of queue that we really have is Swarming. It's not ideal, but
that's life. So we launch crosfleet, which was intended to run on a developer's
machine machine, to run in a recipe and lease a device.

This recipe will stop executing and successfully hand control back to its
caller when the lease is active.

If you're still using this recipe in 2028, don't.
"""

from PB.recipe_engine import result as result_pb2
from PB.go.chromium.org.luci.buildbucket.proto import common as common_pb
from PB.recipes.infra.fleetconsoleleaser import input as input_pb

DEPS = [
    "recipe_engine/cipd",
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
]

PYTHON_VERSION_COMPATIBILITY = 'PY3'

PROPERTIES = input_pb.Inputs

# DEFAULT is a constant used to signal intent to the reader that we are
# deliberately choosing the default for something.
DEFAULT = None


def RunSteps(api, inputs):
  if not inputs.hostname:
    return result_pb2.RawResult(
        status=common_pb.FAILURE,
        summary_markdown="hostname should not be empty",
    )
  crosfleet_path = api.cipd.ensure_tool(
      package="chromiumos/infra/crosfleet/${platform}",
      version="prod",
      executable_path=DEFAULT,
  )
  with api.step.nest("Try to lease device"):
    api.step(
        "run crosfleet CLI",
        cmd=[crosfleet_path, "dut", "lease", f"-host={inputs.hostname}"])
  return result_pb2.RawResult(
      status=common_pb.SUCCESS,
      summary_markdown="successfully leased device",
  )


def GenTests(api):
  yield api.test(
      name='must provide hostname',
      test_data=DEFAULT,
      status='FAILURE',
  )
  yield api.test(
      name='with hostname',) + api.properties(
          input_pb.Inputs(hostname="aaaaa"))
