# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

class CIPDSpec(object):
  # TODO(iannucci): document


  # (pkg, version) -> instance_id
  _VERSION_CACHE = {}
  # (pkg, instance_id) -> Path
  _LOCAL_PKG_PATHS = {}

  def __init__(self, api, pkg, version):
    self._api = api
    self._pkg = pkg
    self._version = version

  def check(self):
    try:
      self.resolve()
      return True
    except self._api.step.StepException:
      self._api.step.active_result.presentation.status = (
        self._ap_api.step.StepSuccess)
      self._api.step.active_result.presentation.step_text = (
        'version %s not found' % (self._version,))
      return False

  def resolve(self):
    key = (self._pkg, self._version)
    if not self._VERSION_CACHE[key]:
      desc = self._api.cipd.describe(self.pkg, self._version)
      self._api.step.active_result.presentation.step_text = (
        'found %r' % desc.pin.instance_id)
      self._VERSION_CACHE[key] = desc.pin.instance_id
    return self._VERSION_CACHE[key]

  @property
  def resolved_instance_id(self):
    ver_key = (self._pkg, self._version)
    return self._VERSION_CACHE.get(ver_key)

  @property
  def local_pkg_path(self):
    iid = self.resolved_instance_id
    if iid:
      return self._LOCAL_PKG_PATHS.get((self._pkg, iid))

  def _ensure_fetched(self):
    # Look up in _VERSION_CACHE directly to avoid redundant resolve in the
    # majority case.
    ret = self.local_pkg_path
    if ret:
      return ret

    tmpfile = self.m.path.mkstemp()
    vers = iid if iid else self._version
    pin = self.cipd.pkg_fetch(tmpfile, self._pkg, vers)
    if not iid:
      ver_key = (self._pkg, self._version)
      self._VERSION_CACHE[ver_key] = pin.instance_id
    self._LOCAL_PKG_PATHS[(self._pkg, iid)] = tmpfile
    return tmpfile

  def deploy(self, root):
    self._api.cipd.pkg_deploy(root, self._ensure_fetched())

  def build(self, root, install_mode, version_file):
    pkg_def = self._api.cipd.PackageDefinition(self._pkg, root, install_mode)
    pkg_def.add_dir(root)
    if version_file:
      pkg_def.add_version_file(version_file)

    tmpfile = self.m.path.mkstemp()
    pin = self._api.cipd.build_from_pkg(pkg_def, tmpfile)
    self._VERSION_CACHE[(self._pkg, self._version)] = pin.instance_id
    self._LOCAL_PKG_PATHS[(self._pkg, pin.instance_id)] = tmpfile

  def ensure_uploaded(self, latest=False):
    iid = self._VERSION_CACHE[(self._pkg, self._version)]
    pkg_path = self._LOCAL_PKG_PATHS[(self._pkg, iid)]
    tags = {}
    if ':' in self._version:
      k, v = self._version.split(':', 1)
      tags[k] = v
    refs = ['latest'] if latest else []
    self._api.cipd.register(self._pkg, pkg_path, tags=tags, refs=refs)

