#!../../../../run.py infra_internal.services.cq.tools.gi
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# You should run this from tools/ directory.
"""This is utility for debugging communication with Gerrit from Linux."""

import os
import sys
if sys.platform != 'linux2':
  print 'WARNING: if you don\'t run on Linux, you are gonna have bad time!'

import rlcompleter
import readline
readline.parse_and_bind("tab: complete")

# These imports aren't used, they are a convenience in interactive session.
import hashlib
import json
import logging
import math
import random
import threading
import subprocess
import unittest
import uuid
import itertools
import argparse
import httplib
import copy
import urlparse
import urllib2
from collections import namedtuple, OrderedDict
import pprint


logging.basicConfig(level=0)

from infra_libs.infra_types import freeze, thaw, FrozenDict
from infra_internal.services.cq import project_utils
from infra_internal.services.cq import gerrit_util
from infra_internal.services.cq.test import test_utils


def pp(obj, *a, **kw):
  return pprint.pprint(thaw(obj), *a, **kw)

gerrit_util._MAX_PROJECTS_PER_QUERY = 2
g = gerrit_util.Gerrit(test_utils.make_config('''
config_groups {
  gerrit {
    url: "https://chromium-review.googlesource.com"
    projects { name: "infra/infra" }
    projects { name: "infra/luci/luci-go" }
    projects { name: "infra/luci/luci-gae" }
    projects { name: "chromium/tools/build" }
    projects { name: "chromium/tools/depot_tools" }
  }
  gerrit {
    url: "https://chrome-internal-review.googlesource.com"
    projects { name: "infra/infra_internal" }
  }
  verifiers {
  }
}
'''))

print 'Welcome to interactive Gerrit "shell"!'
print
print 'To save your work, execute:'
print '>>> save_work("work.py")'
print


def save_work(shell_path):
  # shell_path can contain ~ and env variables,
  # which will be expanded, just like in shell.
  fname = os.path.expanduser(os.path.expandvars(shell_path))
  assert not os.path.exists(fname), 'file %s already exists' % fname
  readline.write_history_file(fname)
  history = open(fname).read()
  this_code = open(__file__).read().splitlines()
  with open(fname, 'w') as fw:
    fw.write('\n'.join(this_code[:-2]))
    fw.write('\n')
    fw.write('# Your history is here.\n'
             '# TODO(you): edit out all errors\n')
    fw.write('\n')
    fw.write(history)
    fw.write('\n')
    fw.write('# TODO(you): (probably) remove the save_work call above.\n')
    fw.write('# End of your history is here.\n'
             '# Bonus: interactivity\n')
    fw.write('\n')
    fw.write('\n'.join(this_code[-2:]))
  print 'saved in', fname

from code import interact
interact(local=locals())
