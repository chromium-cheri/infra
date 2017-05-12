# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import hashlib
import os

from google.appengine.ext import ndb

from oauth2client import xsrfutil


_RANDOM_KEY_LENGTH = 128


def GenerateRandomKey(length=_RANDOM_KEY_LENGTH):
  """Returns a random key at the requested length for cryptographic usage."""
  # After encoded in hex, the length doubles.
  return os.urandom(length/2).encode('hex')


class SecretKey(ndb.Model):
  # Store the secret key.
  secret = ndb.StringProperty(indexed=False)

  @classmethod
  def Get(cls, user_id):
    uid = hashlib.sha256(str(user_id)).hexdigest()
    entity = ndb.Key(cls, uid).get()
    if not entity:
      entity = cls(id=uid, secret=GenerateRandomKey())
      entity.put()
    return entity

