# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

class CIPDSpec(object):
  # TODO(iannucci): document

  # (pkg, version) -> instance_id
  _VERSION_CACHE = {}

  def __init__(self, api, pkg, version):
    self._api = api
    self._pkg = str(pkg)
    self._version = str(version)
    assert self._version != 'implied'
    assert self._version != 'latest'

  def check(self):
    try:
      self.resolve()
      return True
    except self._api.step.StepFailure:
      self._api.step.active_result.presentation.status = (
        self._api.step.SUCCESS)
      self._api.step.active_result.presentation.step_text = (
        'version %s not found' % (self._version,))
      return False

  def resolve(self):
    key = (self._pkg, self._version)
    if key not in self._VERSION_CACHE:
      # by default, make this return no tags in test mode.
      desc = self._api.cipd.describe(
        self._pkg, self._version, test_data_tags=(), test_data_refs=())
      self._api.step.active_result.presentation.step_text = (
        'found %r' % desc.pin.instance_id)
      self._VERSION_CACHE[key] = desc.pin.instance_id
    return self._VERSION_CACHE[key]

  @property
  def resolved_instance_id(self):
    ver_key = (self._pkg, self._version)
    return self._VERSION_CACHE.get(ver_key)

  @property
  def local_pkg_path_dir(self):
    ret = self._api.path['start_dir'].join('cache', '3pp_cipd')
    return ret.join(*self._pkg.split('/'))

  @property
  def local_pkg_path(self):
    iid = self.resolved_instance_id
    ret = self.local_pkg_path_dir.join(iid)
    if iid and self._api.path.exists(ret):
      return ret

  def _ensure_fetched(self):
    # Look up in _VERSION_CACHE directly to avoid redundant resolve in the
    # majority case.
    ret = self.local_pkg_path
    if ret:
      return ret

    iid = self.resolved_instance_id
    if iid:
      fetch_path = self.local_pkg_path_dir.join(iid)
      ret = fetch_path
    else:
      fetch_path = self._api.path.mkstemp()

    vers = iid if iid else self._version
    pin = self._api.cipd.pkg_fetch(fetch_path, self._pkg, vers)
    if not iid:
      ver_key = (self._pkg, self._version)
      self._VERSION_CACHE[ver_key] = pin.instance_id
      local_pkg_dir = self.local_pkg_path_dir
      self._api.file.ensure_directory(
        'ensure cipd pkg cache exists', local_pkg_dir)

      ret = local_pkg_dir.join(pin.instance_id)
      self._api.file.move(
        'mv fetched cipd pkg to cache', fetch_path, ret)
    else:
      self._api.path.mock_add_paths(fetch_path)
    return ret

  def deploy(self, root):
    self._api.cipd.pkg_deploy(root, self._ensure_fetched())
