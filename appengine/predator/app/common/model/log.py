# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This is a customized logger to log information about Predator analysis.

The logger only logs information that clients are interested in."""

from collections import defaultdict
from collections import namedtuple
import hashlib
import json
import logging

from google.appengine.ext import ndb


class Log(ndb.Model):

  info_logs = ndb.JsonProperty(indexed=False, default={})
  warning_logs = ndb.JsonProperty(indexed=False, default={})
  error_logs = ndb.JsonProperty(indexed=False, default={})

  @classmethod
  def _CreateKey(cls, identifiers):
    return ndb.Key(cls.__name__, hashlib.sha1(
        json.dumps(identifiers, sort_keys=True)).hexdigest())

  @classmethod
  def Get(cls, identifiers):
    return cls._CreateKey(identifiers).get()

  @classmethod
  def Create(cls, identifiers):
    return cls(key=cls._CreateKey(identifiers))

  def _logging(self, name, message, level):
    getattr(logging, level)(message)
    getattr(self, '%s_logs' % level).update({name: message})
    self.put()

  def info(self, name, message):
    self._logging(name, message, 'info')

  def warning(self, name, message):
    self._logging(name, message, 'warning')

  def error(self, name, message):
    self._logging(name, message, 'error')

  def Reset(self):
    self.info_logs = {}
    self.warning_logs = {}
    self.error_logs = {}

  def ToDict(self):
    log = {}
    if self.info_logs:
      log['info'] = self.info_logs

    if self.warning_logs:
      log['warning'] = self.warning_logs

    if self.error_logs:
      log['error'] = self.error_logs

    return log
