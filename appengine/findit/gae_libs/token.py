# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import hashlib
import os

from google.appengine.ext import ndb

from oauth2client import xsrfutil

from gae_libs.http import auth_util


_RANDOM_BYTE_LENGTH = 128


def GenerateRandomHexKey(length=_RANDOM_BYTE_LENGTH):
  """Returns a key hexed from random bytes at the given length for crypto."""
  # After encoded in hex, the length doubles.
  return os.urandom(length).encode('hex')


class SecretKey(ndb.Model):
  # Store the secret key.
  secret = ndb.StringProperty(indexed=False)

  @classmethod
  def GetSecretKey(cls, user_id):
    """Gets a secret key for the user and creates it on demand."""
    uid = hashlib.sha256(str(user_id)).hexdigest()
    entity = ndb.Key(cls, uid).get()
    if not entity:
      entity = cls(id=uid, secret=GenerateRandomKey())
      entity.put()
    return entity.secret


def GenerateXSRFToken(user_email, action_id=''):
  """Generates a XSRF token for the given user and action."""
  return xsrfutil.generate_token(
      SecretKey.GetSecretKey('site'), user_id=user_email, action_id=action_id)


def ValidateXSRFToken(user_email, xsrf_token, action_id=''):
  """Returns True if the XSRF token is valid for the given user and action."""
  return xsrfutil.validate_token(
      SecretKey.GetSecretKey('site'), user_id=user_email, action_id=action_id)


class XSRFTokenRequired(object):
  """A decorator to enforce that the XSRF token be validated for the handler."""
  def __init__(self, action_id=''):
    self._action_id = action_id

  def __call__(self, handler_method):
    def VerifyToken(self, *args, **kwargs):
      user_email = auth_util.GetUserEmail()
      xsrf_token = str(self.request.get('xsrf_token'))
    return VerifyToken
