# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import json
import logging

from .util import cached_property
from .git import INVALID

class ConfigRef(object):
  CONVERT = {
    'interval': lambda self, val: float(val),
    'pending_tag_prefix': lambda self, val: str(val),
    'pending_ref_prefix': lambda self, val: str(val),
    'enabled_refglobs': lambda self, val: map(str, list(val)),
  }
  DEFAULTS = {
    'interval': 5.0,
    'pending_tag_prefix': 'refs/pending-tags',
    'pending_ref_prefix': 'refs/pending',
    'enabled_refglobs': [],
  }

  def __init__(self, ref, filename='config.json'):
    self.ref = ref
    self.repo = ref.repo
    self.filename = filename
    self._logger = logging.getLogger('config')

  def __getitem__(self, key):
    return self.current[key]

  @cached_property
  def current(self):
    cur = self.ref.commit

    while cur is not None and cur is not INVALID:
      self._logger.debug('Evaluating config at %s:%s', cur.hsh, self.filename)
      try:
        data = self.repo.run('cat-file', 'blob',
                             '%s:%s' % (cur.hsh, self.filename))
        data = json.loads(data)
        if not isinstance(data, dict):
          self._logger.error('Non-dict config: %r', data)
          continue

        ret = {}
        for k, def_v in self.DEFAULTS.iteritems():
          ret[k] = self.CONVERT[k](self, data.get(k, def_v))

        self._logger.debug('Using configuration at %s: %r', cur.hsh, ret)
        return ret
      except Exception:
        self._logger.exception('Caught exception while processing')
      finally:
        cur = cur.parent
    self._logger.warn('Using default config: %r', self.DEFAULTS)
    return dict(self.DEFAULTS)

  def evaluate(self):
    if hasattr(self, '_current'):
      del self._current
    return self.current
