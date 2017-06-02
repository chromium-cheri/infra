"""TODO(yichunli): DO NOT SUBMIT without one-line documentation for dump.

TODO(yichunli): DO NOT SUBMIT without a detailed description of dump.
"""

# from __future__ import absolute_import
# from __future__ import division
# from __future__ import print_function

# from google3.pyglib import app
# from google3.pyglib import flags

import os
import subprocess
# FLAGS = flags.FLAGS


def deps_dump(build_path, ninja_path):
  """Dump deps file.

  Args:
    build_path: a string representing absolute path for chromium build path.
    ninja_path: a string representing absolute path for ninja.

  Returns:
    A string about deps information. For example:

    obj/base/base_static/base_switches.o: #deps 3, deps mtime 1496165683 (VALID)
       ../../base/base_switches.cc
       ../../base/base_switches.h
       ../../build/build_config.h
  Raises:
    OSError: An error occured accessing path or file doesn't exist
  """
  os.chdir(build_path)
  result = subprocess.check_output([ninja_path, '-t', 'deps'])
  return result


def graph_dump(build_path, ninja_path):
  """Dump graph file.

  Args:
    build_path: a string representing absolute path for chromium build path.
    ninja_path: a string representing absolute path for ninja.

  Returns:
    A string about graph information. For example:

    digraph ninja {
    rankdir="LR"
    node [fontsize=10, shape=box, height=0.25]
    edge [fontsize=10]
    "0x5850050" [label="all"]
    "0x584ffc0" [label="phony", shape=ellipse]
    "0x584ffc0" -> "0x5850050"
    "0x1530240" -> "0x584ffc0" [arrowhead=none]
    "0x1530490" -> "0x584ffc0" [arrowhead=none]
    "0x15306e0" -> "0x584ffc0" [arrowhead=none]

  Raises:
    OSError: An error occured accessing path or file doesn't exist
  """
  os.chdir(build_path)
  result = subprocess.check_output([ninja_path, '-t', 'graph'])
  return result


def main(argv=()):
  del argv  # Unused.
  build_path = '/usr/local/google/home/yichunli/chromium/src/out/Default'
  ninja_path = '/usr/local/google/home/yichunli/ChromeBuild/depot_tools/ninja'
  deps_dump(build_path, ninja_path)


if __name__ == '__main__':
#  app.run()
  main()
