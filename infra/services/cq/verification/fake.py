# coding=utf8
# Copyright (c) 2011 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Fake verifier for use in tests."""

import logging

from infra_internal.services.cq.verification import base


class FakeVerifier(base.Verifier):
  def __init__(self, name, eventual_state, delay=0):
    super(FakeVerifier, self).__init__(name, attempt=None)
    self._eventual_state = eventual_state
    self._delay = delay

  @classmethod
  def from_config(cls, config, rpc_clients, attempt):
    eventual_state = base.VerifierState.UNTRUSTED_PROCESSING
    if config.eventual_state:
      assert config.eventual_state.upper() not in base.VerifierState, (
          'expected stringified VerifierState, got %s' % config.eventual_state)
      eventual_state = base.VerifierState[config.eventual_state.upper()]
    return cls(name=config.name or cls.__name__,
               eventual_state=eventual_state,
               delay=config.delay or 0)

  def update(self):
    if self._delay:
      logging.debug('%s delay %d, state still %s',
                    self.name, self._delay, self.state)
      self._delay -= 1
      return
    error_message= None
    if self._eventual_state == base.VerifierState.FAILED:
      error_message = 'fake error message'
    self._set_state(self._eventual_state, error_message)
    logging.debug('%s state -> %s', self.name, self.state)
