# Copyright (c) 2023 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys
import json
import collections.abc

from pathlib import Path

THIS_FILE = Path(__file__).absolute()

sys.path.append(str(THIS_FILE.parent.parent/'gclient'))

import gclient_eval
from third_party import schema

target_os = sys.argv[1]
target_cpu = sys.argv[2]

builtin_vars = {
  'checkout_android': 'android' in target_os,
  'checkout_chromeos': 'chromeos' in target_os,
  'checkout_fuchsia': 'fuchsia' in target_os,
  'checkout_ios': 'ios' in target_os,
  'checkout_linux': 'unix' in target_os,
  'checkout_mac': 'mac' in target_os,
  'checkout_win': 'win' in target_os,
  # TODO: Allow host and target to vary.
  'host_os': target_os,
  'checkout_arm': 'arm' in target_cpu,
  'checkout_arm64': 'arm64' in target_cpu,
  'checkout_x86': 'x86' in target_cpu,
  'checkout_mips': 'mips' in target_cpu,
  'checkout_mips64': 'mips64' in target_cpu,
  'checkout_ppc': 'ppc' in target_cpu,
  'checkout_s390': 's390' in target_cpu,
  'checkout_x64': 'x64' in target_cpu,
  # TODO: Allow host and target to vary.
  'host_cpu': target_cpu,
}

deps = gclient_eval.Parse(sys.stdin.read(), filename="DEPS", builtin_vars=builtin_vars)

ret = {
  'bool_vars': {
    k: v for k, v in deps['vars'].items()
    if isinstance(v, bool)
  },
  'str_vars': {
    k: v for k, v in deps['vars'].items()
    if isinstance(v, (str, gclient_eval.ConstantString))
  },
  'git_deps': {},
  'cipd_deps': {},
  'recursedeps': deps.get('recursedeps', []),
}

depsVars = dict(deps['vars'])
depsVars.update(builtin_vars)

for deppath, dep in deps['deps'].items():
  if 'condition' in dep:
    if not gclient_eval.EvaluateCondition(dep['condition'], depsVars):
      continue

  if dep['dep_type'] == 'git':
    repo, rev = dep['url'].split('@')
    ret['git_deps'][deppath] = {'repo': repo, 'rev': rev}
  elif dep['dep_type'] == 'cipd':
    ret['cipd_deps'][deppath] = {
      'packages': dep['packages'],
    }
  else:
    sys.exit(f'UNKNOWN dep_type in DEPS: {dep!r}')


def _fix_nodes(obj):
  if isinstance(obj, collections.abc.MutableMapping):
    return dict(obj)
  if isinstance(obj, gclient_eval.ConstantString):
    return obj.value
  return obj

json.dump(ret, sys.stdout, sort_keys=True, indent=2, default=_fix_nodes)
