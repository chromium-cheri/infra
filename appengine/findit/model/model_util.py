# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb


def GetEntityFromUrlsafeKey(urlsafe_key):
  """Tries to retrieve a model from a given urlsafe key."""
  try:
    model = ndb.Key(urlsafe=urlsafe_key).get()
  # Actually ProtocolBufferDecodeError, which is missing from libs.
  except:  # pylint: disable=bare-except
    logging.exception('Coudn\'t get ndb key from given urlsafe key %s',
                      urlsafe_key)
    model = None

  return model
