# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import endpoints

from common import constants
from gae_libs import appengine_util


def IsPrivilegedUser(user_email, is_admin):
  """Returns True if the given email account is authorized for access."""
  return is_admin or (user_email and user_email.endswith('@google.com'))


def IsWhitelistedClientId(client_id):
  """Returns True if the given client id is whitelisted."""
  return client_id == endpoints.API_EXPLORER_CLIENT_ID


def CanServiceAccountTriggerNewAnalysis(account_email):
  """Returns True if the given service account could trigger a new analysis."""
  if not appengine_util.IsStaging():
    whitelisted_app_accounts = constants.WHITELISTED_APP_ACCOUNTS
  else:
    whitelisted_app_accounts = constants.WHITELISTED_STAGING_APP_ACCOUNTS
  return account_email in whitelisted_app_accounts


def CanTriggerNewAnalysis(user_email, is_admin):
  """Returns True if the given email account could trigger a new analysis."""
  return IsPrivilegedUser(user_email, is_admin)
